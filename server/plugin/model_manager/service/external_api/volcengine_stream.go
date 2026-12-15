package external_api

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"

	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
)

// VolcengineStreamClient 火山引擎「流式语音识别」(实时 v2 WebSocket)客户端。
// 与录音文件识别(AUC, NewVolcengineAUCClient)互补：
//   - 流式：把音频字节直接送 WS、边送边识别，适合短音频/字节流(如客服语音消息)。
//   - 文件识别：提交音频 URL 异步轮询，适合长音频。
//
// 凭证为账号级 appid+token（与 AUC 同一火山账号）；cluster 走流式专用值(默认 volcengine_input_common)。
type VolcengineStreamClient struct {
	WSURL   string
	AppID   string
	Token   string
	Cluster string
}

// streamingDefaultCluster 流式识别默认 cluster（区别于当前 v3 录音文件识别资源 ID）。
const streamingDefaultCluster = "volcengine_input_common"

// 协议消息头（见火山 openspeech v2 ASR 二进制协议）。
var (
	streamFullClientWsHeader = []byte{0x11, 0x10, 0x11, 0x00}
	streamAudioOnlyWsHeader  = []byte{0x11, 0x20, 0x11, 0x00}
	streamLastAudioWsHeader  = []byte{0x11, 0x22, 0x11, 0x00}
)

type streamASRResp struct {
	Reqid   string `json:"reqid"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Results []struct {
		Text string `json:"text"`
	} `json:"result,omitempty"`
}

// NewVolcengineStreamClient 构造流式识别客户端。cluster 为空时用流式默认值。
func NewVolcengineStreamClient(appID, token, cluster string) *VolcengineStreamClient {
	if cluster == "" {
		cluster = streamingDefaultCluster
	}
	return &VolcengineStreamClient{
		WSURL:   "wss://openspeech.bytedance.com/api/v2/asr",
		AppID:   appID,
		Token:   token,
		Cluster: cluster,
	}
}

// TranscribeBytes 把音频字节流式识别为文本。format 如 wav/mp3/pcm/ogg/amr。
func (c *VolcengineStreamClient) TranscribeBytes(ctx context.Context, audioData []byte, format string) (string, error) {
	if len(audioData) == 0 {
		return "", fmt.Errorf("音频数据为空")
	}
	if c.Token == "" {
		return "", fmt.Errorf("火山流式语音识别未配置 token")
	}

	dialer := websocket.DefaultDialer
	header := map[string][]string{"Authorization": {fmt.Sprintf("Bearer;%s", c.Token)}}
	conn, _, err := dialer.DialContext(ctx, c.WSURL, header)
	if err != nil {
		return "", fmt.Errorf("连接流式识别失败: %w", err)
	}
	defer conn.Close()

	// 1) 发送完整配置请求。
	if err := conn.WriteMessage(websocket.BinaryMessage,
		buildStreamMessage(streamFullClientWsHeader, gzipDeflate(c.buildConfig(format)))); err != nil {
		return "", fmt.Errorf("发送识别配置失败: %w", err)
	}
	if _, msg, rerr := conn.ReadMessage(); rerr != nil {
		return "", fmt.Errorf("读取配置响应失败: %w", rerr)
	} else if _, perr := parseStreamResponse(msg); perr != nil {
		return "", perr
	}

	// 2) 分段发送音频（每段 5s@16k≈160000B），最后一段用 last 头。
	const segSize = 160000
	var last streamASRResp
	for sent := 0; sent < len(audioData); sent += segSize {
		end := sent + segSize
		isLast := end >= len(audioData)
		if end > len(audioData) {
			end = len(audioData)
		}
		hdr := streamAudioOnlyWsHeader
		if isLast {
			hdr = streamLastAudioWsHeader
		}
		if err := conn.WriteMessage(websocket.BinaryMessage,
			buildStreamMessage(hdr, gzipDeflate(audioData[sent:end]))); err != nil {
			return "", fmt.Errorf("发送音频分段失败: %w", err)
		}
		_, msg, rerr := conn.ReadMessage()
		if rerr != nil {
			return "", fmt.Errorf("读取识别响应失败: %w", rerr)
		}
		resp, perr := parseStreamResponse(msg)
		if perr != nil {
			return "", perr
		}
		last = resp
	}

	if last.Code != 1000 {
		return "", fmt.Errorf("流式识别失败: code=%d msg=%s", last.Code, last.Message)
	}
	if len(last.Results) > 0 {
		return last.Results[0].Text, nil
	}
	return "", nil
}

func (c *VolcengineStreamClient) buildConfig(format string) []byte {
	reqid, _ := uuid.NewV4()
	req := map[string]map[string]any{
		"app":  {"appid": c.AppID, "cluster": c.Cluster, "token": c.Token},
		"user": {"uid": "model_manager_asr"},
		"request": {
			"reqid":       reqid.String(),
			"nbest":       1,
			"workflow":    "audio_in,resample,partition,vad,fe,decode",
			"result_type": "full",
			"sequence":    1,
		},
		"audio": {"format": format, "codec": "raw"},
	}
	b, _ := json.Marshal(req)
	return b
}

func parseStreamResponse(msg []byte) (streamASRResp, error) {
	if len(msg) < 4 {
		return streamASRResp{}, fmt.Errorf("识别响应过短")
	}
	headerSize := msg[0] & 0x0f
	messageType := msg[1] >> 4
	messageCompression := msg[2] & 0x0f
	payload := msg[headerSize*4:]

	var payloadMsg []byte
	var payloadSize int
	switch messageType {
	case 0b1001: // SERVER_FULL_RESPONSE
		payloadSize = int(binary.BigEndian.Uint32(payload[0:4]))
		payloadMsg = payload[4:]
	case 0b1011: // SERVER_ACK
		if len(payload) >= 8 {
			payloadSize = int(binary.BigEndian.Uint32(payload[4:8]))
			payloadMsg = payload[8:]
		}
	case 0b1111: // SERVER_ERROR_RESPONSE
		code := int32(binary.BigEndian.Uint32(payload[:4]))
		payloadMsg = payload[8:]
		return streamASRResp{}, fmt.Errorf("流式识别错误: code=%d msg=%s", code, string(payloadMsg))
	}
	if payloadSize == 0 {
		return streamASRResp{}, nil
	}
	if messageCompression == 0b0001 { // GZIP
		payloadMsg = gzipInflate(payloadMsg)
	}
	var resp streamASRResp
	if err := json.Unmarshal(payloadMsg, &resp); err != nil {
		return streamASRResp{}, fmt.Errorf("解析识别响应失败: %w", err)
	}
	return resp, nil
}

func buildStreamMessage(header, payload []byte) []byte {
	sizeArr := make([]byte, 4)
	binary.BigEndian.PutUint32(sizeArr, uint32(len(payload)))
	msg := make([]byte, 0, len(header)+4+len(payload))
	msg = append(msg, header...)
	msg = append(msg, sizeArr...)
	msg = append(msg, payload...)
	return msg
}

func gzipDeflate(input []byte) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write(input)
	_ = w.Close()
	return b.Bytes()
}

func gzipInflate(input []byte) []byte {
	r, err := gzip.NewReader(bytes.NewReader(input))
	if err != nil {
		return input
	}
	defer r.Close()
	out, _ := io.ReadAll(r)
	return out
}
