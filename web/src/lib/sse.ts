import { ApiRequestError } from "./api"

export interface SSEEvent {
  event: string
  data: string
}

/**
 * Reads a Server-Sent Events stream over fetch so Authorization headers and
 * AbortSignal work identically to JSON API calls.
 */
export async function consumeSSE(
  path: string,
  headers: Record<string, string>,
  onEvent: (event: SSEEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  let response: Response
  try {
    response = await fetch(path, {
      signal,
      headers: { Accept: "text/event-stream", ...headers },
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error
    throw new ApiRequestError("Connection to the local host failed", 0, "network")
  }

  if (!response.ok) {
    let code = "http_" + response.status
    let message = `Request failed (${response.status})`
    try {
      const payload = (await response.json()) as { error?: { code?: string; message?: string } }
      if (payload.error?.code) code = payload.error.code
      if (payload.error?.message) message = payload.error.message
    } catch {
      // keep fallback
    }
    throw new ApiRequestError(message, response.status, code)
  }

  if (!response.body) return
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ""

  const flushBlock = (block: string) => {
    let eventName = "message"
    const dataLines: string[] = []
    for (const rawLine of block.split("\n")) {
      const line = rawLine.replace(/\r$/, "")
      if (!line || line.startsWith(":")) continue
      if (line.startsWith("event:")) {
        eventName = line.slice(6).trim() || "message"
      } else if (line.startsWith("data:")) {
        dataLines.push(line.slice(5).trimStart())
      }
    }
    if (dataLines.length > 0) {
      onEvent({ event: eventName, data: dataLines.join("\n") })
    }
  }

  try {
    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      buffer = buffer.replace(/\r\n/g, "\n")
      let sep = buffer.indexOf("\n\n")
      while (sep !== -1) {
        const block = buffer.slice(0, sep)
        buffer = buffer.slice(sep + 2)
        if (block.trim()) flushBlock(block)
        sep = buffer.indexOf("\n\n")
      }
    }
    buffer += decoder.decode()
    if (buffer.trim()) flushBlock(buffer.replace(/\r\n/g, "\n"))
  } finally {
    reader.releaseLock()
  }
}
