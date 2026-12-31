import katex from 'katex'

function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function renderMath(expr: string, displayMode: boolean): string {
  try {
    return katex.renderToString(expr.trim(), {
      displayMode,
      throwOnError: false,
      strict: false,
    })
  } catch {
    return escapeHtml(expr)
  }
}

function renderInline(raw: string): string {
  const placeholders: string[] = []
  const stash = (html: string) => {
    const idx = placeholders.length
    placeholders.push(html)
    return `\u0000${idx}\u0000`
  }

  let text = raw

  text = text.replace(/`([^`\n]+)`/g, (_, code) =>
    stash(
      `<code class="px-1.5 py-0.5 rounded-md bg-white/[0.08] text-[#a8c7fa] font-mono text-[0.88em]">${escapeHtml(code)}</code>`,
    ),
  )

  text = text.replace(/\$\$([^$\n]+?)\$\$/g, (_, expr) =>
    stash(
      `<span class="block my-3 py-2.5 px-4 rounded-2xl bg-white/[0.03] overflow-x-auto text-[#e8eaed]">${renderMath(expr, true)}</span>`,
    ),
  )

  text = text.replace(/\\\[(.+?)\\\]/g, (_, expr) =>
    stash(
      `<span class="block my-3 py-2.5 px-4 rounded-2xl bg-white/[0.03] overflow-x-auto text-[#e8eaed]">${renderMath(expr, true)}</span>`,
    ),
  )

  text = text.replace(/\\\((.+?)\\\)/g, (_, expr) => stash(renderMath(expr, false)))

  text = text.replace(/(?<!\\)\$(?!\s)([^$\n]+?)(?<!\s)\$/g, (_, expr) =>
    stash(renderMath(expr, false)),
  )

  text = escapeHtml(text)

  text = text.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, (_, label, url) =>
    stash(
      `<a href="${url}" target="_blank" rel="noopener noreferrer" class="text-[#a8c7fa] underline underline-offset-2 hover:text-[#d2e3fc]">${label}</a>`,
    ),
  )

  text = text.replace(/\*\*(.+?)\*\*/g, '<strong class="font-semibold text-[#f1f3f4]">$1</strong>')
  text = text.replace(/__(.+?)__/g, '<strong class="font-semibold text-[#f1f3f4]">$1</strong>')
  text = text.replace(/~~(.+?)~~/g, '<del class="text-[#9aa0a6]">$1</del>')
  text = text.replace(/(?<!\*)\*([^*\n]+)\*(?!\*)/g, '<em class="italic text-[#e8eaed]">$1</em>')

  return text.replace(/\u0000(\d+)\u0000/g, (_, idx) => placeholders[Number(idx)] ?? '')
}

function splitTableRow(line: string): string[] {
  const trimmed = line.trim().replace(/^\|/, '').replace(/\|$/, '')
  return trimmed.split('|').map((cell) => cell.trim())
}

function isTableSeparator(line: string): boolean {
  const trimmed = line.trim()
  if (!trimmed.includes('|') || !trimmed.includes('-')) return false
  const cells = splitTableRow(trimmed)
  return cells.length > 0 && cells.every((c) => /^:?-{3,}:?$/.test(c))
}

export function renderMarkdown(source: string): string {
  const normalized = source.replace(/\r\n?/g, '\n')
  const lines = normalized.split('\n')
  const out: string[] = []

  let i = 0
  while (i < lines.length) {
    const line = lines[i]
    const trimmed = line.trim()

    if (trimmed === '') {
      i += 1
      continue
    }

    if (trimmed.startsWith('```')) {
      const lang = escapeHtml(trimmed.slice(3).trim())
      const codeLines: string[] = []
      i += 1
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        codeLines.push(lines[i])
        i += 1
      }
      if (i < lines.length) i += 1
      const header = lang
        ? `<div class="px-4 py-1.5 text-[11px] font-mono text-[#9aa0a6] border-b border-white/[0.06]">${lang}</div>`
        : ''
      out.push(
        `<div class="my-4 rounded-2xl bg-white/[0.04] overflow-hidden">${header}<pre class="p-4 overflow-x-auto text-[13px] font-mono leading-relaxed text-[#e8eaed]"><code>${escapeHtml(codeLines.join('\n'))}</code></pre></div>`,
      )
      continue
    }

    if (trimmed.startsWith('$$') || trimmed.startsWith('\\[')) {
      const closing = trimmed.startsWith('$$') ? '$$' : '\\]'
      const opening = trimmed.startsWith('$$') ? '$$' : '\\['
      if (trimmed.length > opening.length + closing.length && trimmed.endsWith(closing)) {
        const inner = trimmed.slice(opening.length, -closing.length).trim()
        out.push(
          `<div class="my-4 py-3 px-4 rounded-2xl bg-white/[0.03] overflow-x-auto text-[#e8eaed]">${renderMath(inner, true)}</div>`,
        )
        i += 1
        continue
      }
      const mathLines: string[] = []
      const firstRest = trimmed.slice(opening.length).trim()
      if (firstRest) mathLines.push(firstRest)
      i += 1
      while (i < lines.length && !lines[i].trim().endsWith(closing)) {
        mathLines.push(lines[i])
        i += 1
      }
      if (i < lines.length) {
        const lastRest = lines[i].trim().slice(0, -closing.length).trim()
        if (lastRest) mathLines.push(lastRest)
        i += 1
      }
      out.push(
        `<div class="my-4 py-3 px-4 rounded-2xl bg-white/[0.03] overflow-x-auto text-[#e8eaed]">${renderMath(mathLines.join('\n'), true)}</div>`,
      )
      continue
    }

    if (trimmed.includes('|') && i + 1 < lines.length && isTableSeparator(lines[i + 1])) {
      const headers = splitTableRow(trimmed)
      i += 2
      const rows: string[][] = []
      while (i < lines.length && lines[i].trim().includes('|') && lines[i].trim() !== '') {
        rows.push(splitTableRow(lines[i]))
        i += 1
      }
      const thead = `<thead><tr class="border-b border-white/[0.1]">${headers
        .map(
          (h) =>
            `<th class="py-2.5 px-3 text-left text-xs font-medium text-[#d2d6dc]">${renderInline(h)}</th>`,
        )
        .join('')}</tr></thead>`
      const tbody = `<tbody class="divide-y divide-white/[0.06]">${rows
        .map(
          (row) =>
            `<tr>${headers
              .map(
                (_, colIdx) =>
                  `<td class="py-2.5 px-3 text-sm text-[#e8eaed] align-top">${renderInline(row[colIdx] ?? '')}</td>`,
              )
              .join('')}</tr>`,
        )
        .join('')}</tbody>`
      out.push(
        `<div class="my-4 overflow-x-auto rounded-2xl bg-white/[0.02]"><table class="w-full border-collapse">${thead}${tbody}</table></div>`,
      )
      continue
    }

    if (/^([-*_])\1{2,}$/.test(trimmed)) {
      out.push('<hr class="my-6 border-white/[0.08]" />')
      i += 1
      continue
    }

    const headingMatch = trimmed.match(/^(#{1,6})\s+(.+)$/)
    if (headingMatch) {
      const level = headingMatch[1].length
      const sizes: Record<number, string> = {
        1: 'text-2xl font-semibold mt-6 mb-3 text-[#f1f3f4]',
        2: 'text-xl font-semibold mt-5 mb-2.5 text-[#f1f3f4]',
        3: 'text-lg font-medium mt-5 mb-2 text-[#f1f3f4]',
        4: 'text-base font-medium mt-4 mb-2 text-[#e8eaed]',
        5: 'text-sm font-medium mt-3 mb-1.5 text-[#e8eaed]',
        6: 'text-xs font-medium uppercase tracking-wider mt-3 mb-1.5 text-[#9aa0a6]',
      }
      out.push(`<h${level} class="${sizes[level]}">${renderInline(headingMatch[2])}</h${level}>`)
      i += 1
      continue
    }

    if (trimmed.startsWith('>')) {
      const quoteLines: string[] = []
      while (i < lines.length && lines[i].trim().startsWith('>')) {
        quoteLines.push(lines[i].trim().replace(/^>\s?/, ''))
        i += 1
      }
      out.push(
        `<blockquote class="my-4 pl-4 border-l-2 border-[#a8c7fa]/50 text-[#d2d6dc] italic space-y-1">${quoteLines.map((l) => `<p>${renderInline(l)}</p>`).join('')}</blockquote>`,
      )
      continue
    }

    if (/^[-*+]\s+/.test(trimmed)) {
      const items: string[] = []
      while (i < lines.length && /^[-*+]\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^[-*+]\s+/, ''))
        i += 1
      }
      out.push(
        `<ul class="my-3 pl-5 list-disc space-y-1.5 text-[#e8eaed]">${items.map((item) => `<li>${renderInline(item)}</li>`).join('')}</ul>`,
      )
      continue
    }

    if (/^\d+\.\s+/.test(trimmed)) {
      const items: string[] = []
      while (i < lines.length && /^\d+\.\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^\d+\.\s+/, ''))
        i += 1
      }
      out.push(
        `<ol class="my-3 pl-5 list-decimal space-y-1.5 text-[#e8eaed]">${items.map((item) => `<li>${renderInline(item)}</li>`).join('')}</ol>`,
      )
      continue
    }

    const paraLines: string[] = []
    while (i < lines.length) {
      const cur = lines[i].trim()
      if (
        cur === '' ||
        cur.startsWith('```') ||
        cur.startsWith('$$') ||
        cur.startsWith('\\[') ||
        (cur.includes('|') && i + 1 < lines.length && isTableSeparator(lines[i + 1])) ||
        /^([-*_])\1{2,}$/.test(cur) ||
        /^#{1,6}\s+/.test(cur) ||
        cur.startsWith('>') ||
        /^[-*+]\s+/.test(cur) ||
        /^\d+\.\s+/.test(cur)
      ) {
        break
      }
      paraLines.push(lines[i])
      i += 1
    }
    out.push(`<p class="my-3 leading-[1.75] text-[#e8eaed]">${paraLines.map((l) => renderInline(l)).join('<br />')}</p>`)
  }

  return out.join('\n')
}
