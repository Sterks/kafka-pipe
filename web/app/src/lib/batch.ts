// Surgical read/write of the kafka.batch.{size,timeout} settings inside a
// connector's YAML, preserving the rest of the file (comments, formatting).
// All connector classes nest batch the same way: kafka.batch.size / .timeout.

export interface BatchSettings {
  size: number
  timeout: string
}

function leading(s: string): number {
  return s.match(/^(\s*)/)?.[1].length ?? 0
}

function batchBlockStart(lines: string[]): number {
  return lines.findIndex((l) => /^\s*batch:\s*$/.test(l))
}

export function readBatch(yaml: string): BatchSettings | null {
  const lines = yaml.split('\n')
  const bi = batchBlockStart(lines)
  if (bi < 0) return null

  const indent = leading(lines[bi])
  let size: number | null = null
  let timeout: string | null = null
  for (let i = bi + 1; i < lines.length; i++) {
    const l = lines[i]
    if (!l.trim()) continue
    if (leading(l) <= indent) break
    const ms = l.match(/^\s*size:\s*(\S+)/)
    if (ms) size = Number(ms[1])
    const mt = l.match(/^\s*timeout:\s*(\S+)/)
    if (mt) timeout = mt[1].replace(/^["']|["']$/g, '')
  }
  if (size === null && timeout === null) return null
  return { size: size ?? 0, timeout: timeout ?? '' }
}

// writeBatch returns the YAML with batch size/timeout replaced, or null if there
// is no batch block to edit.
export function writeBatch(yaml: string, size: number, timeout: string): string | null {
  const lines = yaml.split('\n')
  const bi = batchBlockStart(lines)
  if (bi < 0) return null

  const indent = leading(lines[bi])
  let touched = false
  for (let i = bi + 1; i < lines.length; i++) {
    const l = lines[i]
    if (!l.trim()) continue
    if (leading(l) <= indent) break
    if (/^\s*size:/.test(l)) {
      lines[i] = l.replace(/size:\s*\S+/, `size: ${size}`)
      touched = true
    } else if (/^\s*timeout:/.test(l)) {
      lines[i] = l.replace(/timeout:\s*\S+/, `timeout: ${timeout}`)
      touched = true
    }
  }
  return touched ? lines.join('\n') : null
}
