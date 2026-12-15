export function sanitizeInternalRedirect(candidate: string | null | undefined): string | null {
  if (
    !candidate ||
    candidate !== candidate.trim() ||
    !candidate.startsWith('/') ||
    candidate.startsWith('//') ||
    candidate.includes('\\') ||
    /[\u0000-\u001F\u007F]/.test(candidate)
  ) {
    return null
  }

  try {
    const baseOrigin = 'https://nuwa.local'
    const parsed = new URL(candidate, baseOrigin)
    return parsed.origin === baseOrigin ? candidate : null
  } catch {
    return null
  }
}
