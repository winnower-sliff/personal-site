import { createReadStream, existsSync, statSync } from 'node:fs'
import { resolve } from 'node:path'

// dev 下 cwd 通常是 frontend，也可能是项目根；两种都试
const CANDIDATES = [
  resolve(process.cwd(), '..', 'deploy', 'media', 'index.mp4'),
  resolve(process.cwd(), 'deploy', 'media', 'index.mp4'),
]
const VIDEO = CANDIDATES.find((p) => existsSync(p))

export default defineEventHandler((event) => {
  if (!import.meta.dev) {
    throw createError({ statusCode: 404, statusMessage: 'Not Found' })
  }
  if (!VIDEO) {
    throw createError({
      statusCode: 404,
      statusMessage: 'video not found: place deploy/media/index.mp4',
    })
  }

  const size = statSync(VIDEO).size
  const range = getRequestHeader(event, 'range')

  if (range) {
    const m = /bytes=(\d*)-(\d*)/.exec(range)
    if (m) {
      let start = m[1] ? parseInt(m[1], 10) : 0
      let end = m[2] ? parseInt(m[2], 10) : size - 1
      if (start >= size || start > end) {
        setResponseHeader(event, 'Content-Range', `bytes */${size}`)
        throw createError({ statusCode: 416, statusMessage: 'Range Not Satisfiable' })
      }
      if (end >= size) end = size - 1
      setResponseHeaders(event, {
        'Content-Range': `bytes ${start}-${end}/${size}`,
        'Accept-Ranges': 'bytes',
        'Content-Length': String(end - start + 1),
        'Content-Type': 'video/mp4',
      })
      setResponseStatus(event, 206)
      return sendStream(event, createReadStream(VIDEO, { start, end }))
    }
  }

  setResponseHeaders(event, {
    'Accept-Ranges': 'bytes',
    'Content-Length': String(size),
    'Content-Type': 'video/mp4',
  })
  return sendStream(event, createReadStream(VIDEO))
})
