export const buildSourceStoryboardFrameUrls = (
  videoUrl: string,
  durationSeconds: number,
  maxFrames = 6
): string[] => {
  const source = videoUrl.trim()
  if (!source || !Number.isFinite(durationSeconds) || durationSeconds <= 0 || maxFrames <= 0) {
    return []
  }
  const frameCount = Math.min(maxFrames, Math.max(3, Math.round(durationSeconds / 2)))
  const start = Math.min(0.5, durationSeconds * 0.1)
  const end = Math.max(start, durationSeconds - Math.min(0.5, durationSeconds * 0.1))
  const separator = source.includes('?') ? '&' : '?'
  const urls = new Set<string>()
  for (let index = 0; index < frameCount; index += 1) {
    const progress = frameCount === 1 ? 0.5 : index / (frameCount - 1)
    const offset = start + (end - start) * progress
    urls.add(`${source}${separator}vframe/jpg/offset/${offset.toFixed(2)}`)
  }
  return [...urls]
}
