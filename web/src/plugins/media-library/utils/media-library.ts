// 与后端 /mediaLibrary/previewAsset 对应。该路由挂在 private 组(JWT+Casbin),
// 只返回地址不带凭证:调用方必须用带 x-token 的 fetch 取 blob(见 AuthImage / useMediaAssetPreview),
// 别把它直接塞进 <img src>——那只能靠 cookie 回落侥幸成立。
export const getMediaAssetPreviewUrl = (assetId: number): string =>
  `${import.meta.env.VITE_BASE_API || '/api'}/mediaLibrary/previewAsset?id=${assetId}`
