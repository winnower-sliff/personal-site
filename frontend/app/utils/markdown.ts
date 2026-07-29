import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js'

let _md: MarkdownIt | null = null

export function useMarkdown(): MarkdownIt {
  if (!_md) {
    _md = new MarkdownIt({
      html: true,
      linkify: true,
      highlight(code: string, lang: string): string {
        const language = lang && hljs.getLanguage(lang) ? lang : 'plaintext'
        try {
          return `<pre class="hljs"><code>${hljs.highlight(code, { language }).value}</code></pre>`
        } catch {
          return `<pre class="hljs"><code>${_md!.utils.escapeHtml(code)}</code></pre>`
        }
      },
    })
  }
  return _md
}

export function renderMarkdown(content: string): string {
  return useMarkdown().render(content || '')
}
