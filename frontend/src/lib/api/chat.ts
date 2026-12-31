import { API_BASE, ApiError, clearCsrfToken, getCsrfToken, request, type MessageResult } from './client'

export interface Persona {
  id: number
  slug: string
  name: string
  tagline: string
  description: string
  avatar_svg: string
}

export interface ExplanationStyle {
  id: number
  slug: string
  label: string
  prompt: string
}

export interface Chat {
  id: number
  title: string
  topic: string
  explanation_style: string
  persona: Persona
  created_at: string
  updated_at: string
}

export interface ChatMessage {
  id: number
  chat_id: number
  parent_id: number | null
  role: 'user' | 'assistant'
  content: string
  created_at: string
}

export interface CreateChatPayload {
  title?: string
  topic: string
  persona_id: number
  explanation_style: string
}

export interface UpdateChatPayload {
  title?: string
  persona_id?: number
  explanation_style?: string
}

export interface StreamHandlers {
  signal?: AbortSignal
  onDelta: (delta: string) => void
  onDone?: (payload: { user_message?: ChatMessage; assistant_message: ChatMessage }) => void
}

async function openPostStream(
  path: string,
  body: unknown,
  signal?: AbortSignal,
  retried = false,
): Promise<Response> {
  const csrfToken = await getCsrfToken()
  const res = await fetch(`${API_BASE}${path}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-CSRF-Token': csrfToken,
    },
    credentials: 'include',
    signal,
    body: JSON.stringify(body),
  })

  if (res.status === 403 && !retried) {
    const clone = res.clone()
    const payload = await clone.json().catch(() => null)
    if (payload && typeof payload.error === 'string' && payload.error.toLowerCase().includes('csrf')) {
      clearCsrfToken()
      return openPostStream(path, body, signal, true)
    }
  }

  if (!res.ok) {
    const data = await res.json().catch(() => ({}))
    const message =
      typeof data?.error === 'string' ? data.error : `Request failed (${res.status})`
    throw new ApiError(res.status, message)
  }

  return res
}

async function consumeSSE(res: Response, handlers: StreamHandlers) {
  if (!res.body) {
    throw new ApiError(500, 'Empty stream body')
  }

  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  while (true) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })

    let sepIndex = buffer.indexOf('\n\n')
    while (sepIndex !== -1) {
      const rawBlock = buffer.slice(0, sepIndex)
      buffer = buffer.slice(sepIndex + 2)
      sepIndex = buffer.indexOf('\n\n')

      let eventName = 'message'
      let dataLine = ''
      for (const line of rawBlock.split('\n')) {
        if (line.startsWith('event:')) {
          eventName = line.slice(6).trim()
        } else if (line.startsWith('data:')) {
          dataLine += line.slice(5).trim()
        }
      }

      if (!dataLine) continue
      const parsed = JSON.parse(dataLine)
      if (eventName === 'delta' && typeof parsed.delta === 'string') {
        handlers.onDelta(parsed.delta)
      } else if (eventName === 'done') {
        handlers.onDone?.(parsed)
      } else if (eventName === 'error') {
        throw new ApiError(500, parsed.error || 'Stream error')
      }
    }
  }
}

export const chatApi = {
  listPersonas() {
    return request<{ personas: Persona[] }>('GET', '/api/v1/personas')
  },
  listExplanationStyles() {
    return request<{ styles: ExplanationStyle[] }>('GET', '/api/v1/explanation-styles')
  },
  listChats() {
    return request<{ chats: Chat[] }>('GET', '/api/v1/chats')
  },
  getChat(id: number) {
    return request<{ chat: Chat }>('GET', `/api/v1/chats/${id}`)
  },
  createChat(payload: CreateChatPayload) {
    return request<{ chat: Chat }>('POST', '/api/v1/chats', payload)
  },
  updateChat(id: number, payload: UpdateChatPayload) {
    return request<{ chat: Chat }>('PATCH', `/api/v1/chats/${id}`, payload)
  },
  deleteChat(id: number) {
    return request<MessageResult>('DELETE', `/api/v1/chats/${id}`)
  },
  listMessages(chatId: number) {
    return request<{ messages: ChatMessage[] }>('GET', `/api/v1/chats/${chatId}/messages`)
  },
  async streamMessage(chatId: number, content: string, parentId: number | null, handlers: StreamHandlers) {
    const body = parentId !== null ? { content, parent_id: parentId } : { content }
    const res = await openPostStream(`/api/v1/chats/${chatId}/messages/stream`, body, handlers.signal)
    await consumeSSE(res, handlers)
  },
  async regenerateMessage(
    chatId: number,
    userMessageId: number,
    differentAngle: boolean,
    handlers: StreamHandlers,
  ) {
    const res = await openPostStream(
      `/api/v1/chats/${chatId}/messages/regenerate`,
      {
        user_message_id: userMessageId,
        different_angle: differentAngle,
      },
      handlers.signal,
    )
    await consumeSSE(res, handlers)
  },
  async continueMessage(chatId: number, assistantMessageId: number, handlers: StreamHandlers) {
    const res = await openPostStream(
      `/api/v1/chats/${chatId}/messages/continue`,
      {
        assistant_message_id: assistantMessageId,
      },
      handlers.signal,
    )
    await consumeSSE(res, handlers)
  },
}
