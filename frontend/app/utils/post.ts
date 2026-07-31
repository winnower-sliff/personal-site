export function readingMinutes(content?: string): number {
  if (!content) return 0
  const chars = content.replace(/\s+/g, '').length
  return Math.max(1, Math.round(chars / 400))
}
