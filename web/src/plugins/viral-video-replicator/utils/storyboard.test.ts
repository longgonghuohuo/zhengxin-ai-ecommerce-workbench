import { describe, expect, it } from 'vitest'
import { buildSourceStoryboardFrameUrls } from './storyboard'

describe('buildSourceStoryboardFrameUrls', () => {
  it('builds ordered Qiniu frame URLs across the source duration', () => {
    const result = buildSourceStoryboardFrameUrls('https://cdn.example.com/source.mp4', 15.12, 6)

    expect(result).toHaveLength(6)
    expect(result[0]).toBe('https://cdn.example.com/source.mp4?vframe/jpg/offset/0.50')
    expect(result.at(-1)).toBe('https://cdn.example.com/source.mp4?vframe/jpg/offset/14.62')
  })

  it('does not fabricate frames for invalid input', () => {
    expect(buildSourceStoryboardFrameUrls('', 10)).toEqual([])
    expect(buildSourceStoryboardFrameUrls('https://cdn.example.com/source.mp4', 0)).toEqual([])
  })
})
