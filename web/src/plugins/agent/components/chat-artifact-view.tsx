import { Button } from "@/components/ui/button";
import { Loader2, Copy, RefreshCw, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Artifact } from "../types/artifacts";
import { cn } from "@/lib/utils";
import { copyText } from "@/lib/clipboard";

// Define a new component for artifact previews
const ArtifactView = ({
  artifact,
  onClose,
}: {
  artifact: Artifact;
  onClose: () => void;
}) => {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [iframeKey, setIframeKey] = useState(Date.now());
  const previousArtifactRef = useRef<Artifact | null>(null);

  useEffect(() => {
    if (previousArtifactRef.current?.messageId !== artifact.messageId) {
      setIframeKey(Date.now());
    }
    previousArtifactRef.current = artifact;
  }, [artifact]);

  // Force refresh the iframe
  const handleRefresh = () => {
    setLoading(true);
    setIframeKey(Date.now());
  };

  // Handle iframe load event
  const handleIframeLoad = () => {
    setLoading(false);
  };

  // Get content to display in iframe
  const getContent = () => {
    if (!artifact?.content) return "";

    const content = artifact.content;
    const contentType = artifact.contentType || "text";

    try {
      switch (contentType) {
        case "html":
          return content;
        case "markdown":
          return `<!DOCTYPE html>
              <html>
              <head>
                <meta charset="UTF-8">
                <meta name="viewport" content="width=device-width, initial-scale=1.0">
                <style>
                  body { font-family: -apple-system, BlinkMacSystemFont, system-ui, sans-serif; line-height: 1.5; padding: 1rem; }
                  pre { background: #faf9f5; padding: 1rem; border-radius: 0.25rem; overflow-x: auto; }
                  code { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; }
                  img { max-width: 100%; }
                  table { border-collapse: collapse; width: 100%; margin: 1rem 0; }
                  th, td { border: 1px solid #e8e6dc; padding: 0.5rem; }
                  th { background: #faf9f5; }
                </style>
              </head>
              <body>
                <div id="content"></div>
                <script src="https://cdn.jsdelivr.net/npm/marked/marked.min.js"></script>
                <script>
                  document.getElementById('content').innerHTML = marked.parse(${JSON.stringify(content)});
                </script>
              </body>
              </html>`;
        case "json":
          try {
            const jsonObj = JSON.parse(content);
            const formattedJson = JSON.stringify(jsonObj, null, 2);
            return `<!DOCTYPE html>
                <html>
                <head>
                  <meta charset="UTF-8">
                  <meta name="viewport" content="width=device-width, initial-scale=1.0">
                  <style>
                    body { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; padding: 1rem; }
                    pre { white-space: pre-wrap; }
                    .json-key { color: #0451a5; }
                    .json-value { color: #09885a; }
                    .json-string { color: #a31515; }
                    .json-boolean { color: #0000ff; }
                    .json-null { color: #0000ff; }
                  </style>
                </head>
                <body>
                  <pre id="json">${formattedJson.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")}</pre>
                  <script>
                    const jsonStr = document.getElementById('json').innerHTML;
                    document.getElementById('json').innerHTML = jsonStr.replace(/"([^"]+)":/g, '<span class="json-key">"$1":</span>');
                  </script>
                </body>
                </html>`;
          } catch (e) {
            return `<pre>${content}</pre>`;
          }
        case "mermaid":
          return `<!DOCTYPE html>
              <html>
              <head>
                <meta charset="UTF-8">
                <meta name="viewport" content="width=device-width, initial-scale=1.0">
                <script src="https://cdn.jsdelivr.net/npm/mermaid/dist/mermaid.min.js"></script>
                <script>mermaid.initialize({startOnLoad:true});</script>
              </head>
              <body>
                <div class="mermaid">
                  ${content}
                </div>
              </body>
              </html>`;
        case "txt":
        default:
          return `<!DOCTYPE html>
              <html>
              <head>
                <meta charset="UTF-8">
                <meta name="viewport" content="width=device-width, initial-scale=1.0">
                <style>
                  body { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; padding: 1rem; white-space: pre-wrap; }
                </style>
              </head>
              <body>
                ${content.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")}
              </body>
              </html>`;
      }
    } catch (err) {
      setError("Failed to render content");
      return `<div>Error rendering content</div>`;
    }
  };

  // Copy the artifact content
  const copyContent = () => {
    if (artifact?.content) {
      copyText(artifact.content).then((ok) => {
        if (!ok) console.error("Could not copy content");
      });
    }
  };

  if (!artifact) {
    return null;
  }

  return (
    <div className="w-[max(480px,40vw)] bg-background border-l border-border z-50 shadow-xl flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between border-b border-border p-3">
        <div className="flex items-center gap-2 overflow-hidden">
          <span className="font-medium text-sm truncate">
            {artifact.title
              ? artifact.title
              : `${artifact.contentType?.charAt(0).toUpperCase()}${artifact.contentType?.slice(1) || ""} 预览`}
          </span>
          {loading && (
            <div className="flex items-center gap-1 text-xs text-muted-foreground">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              <span>加载中...</span>
            </div>
          )}
        </div>
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7"
            onClick={copyContent}
            title="复制内容"
          >
            <Copy className="h-3.5 w-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7"
            onClick={handleRefresh}
            title="刷新"
          >
            <RefreshCw
              className={cn("h-3.5 w-3.5", loading && "animate-spin")}
            />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7"
            onClick={onClose}
            title="关闭"
          >
            <X className="h-3.5 w-3.5" />
          </Button>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-hidden">
        {error ? (
          <div className="p-4 text-destructive">{error}</div>
        ) : (
          <iframe
            key={iframeKey}
            className="w-full h-full border-0"
            srcDoc={getContent()}
            title={artifact.title || "Preview"}
            sandbox="allow-scripts"
            onLoad={handleIframeLoad}
          />
        )}
      </div>
    </div>
  );
};

export default ArtifactView;
