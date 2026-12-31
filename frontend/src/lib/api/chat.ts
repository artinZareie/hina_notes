import { request, type MessageResult } from './client'

export interface Persona {
  id: number
  slug: string
  name: string
  tagline: string
  description: string
  avatar_svg: string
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

export const chatApi = {
  listPersonas() {
    return request<{ personas: Persona[] }>('GET', '/api/v1/personas')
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
}
