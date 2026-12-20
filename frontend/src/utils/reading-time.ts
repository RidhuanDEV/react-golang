export function calculateReadingTime(content: string): number {
  const wordsPerMinute: number = 200;
  const wordCount: number = content.trim().split(/\s+/).length;
  const minutes: number = Math.ceil(wordCount / wordsPerMinute);
  return minutes > 0 ? minutes : 1;
}
