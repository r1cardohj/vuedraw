import { invoke } from './invoke'

export interface FetchInit {
  method?: string
  headers?: Record<string, string>
  body?: string
  timeoutMs?: number
}

export interface FetchResponse {
  readonly url: string
  readonly status: number
  readonly statusText: string
  readonly ok: boolean
  readonly headers: Record<string, string[]>
  text(): Promise<string>
  json<T = unknown>(): Promise<T>
  arrayBuffer(): Promise<ArrayBuffer>
}

interface NativeFetchResponse {
  url: string
  status: number
  statusText: string
  headers: Record<string, string[]>
  bodyText: string
  bodyBase64: string
}

function decodeBase64(value: string): Uint8Array {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/'
  const input = value.replace(/[\r\n]/g, '')
  const bytes: number[] = []
  for (let index = 0; index < input.length; index += 4) {
    const first = alphabet.indexOf(input[index] ?? '')
    const second = alphabet.indexOf(input[index + 1] ?? '')
    const third = input[index + 2] === '=' ? 0 : alphabet.indexOf(input[index + 2] ?? '')
    const fourth = input[index + 3] === '=' ? 0 : alphabet.indexOf(input[index + 3] ?? '')
    const combined = (first << 18) | (second << 12) | (third << 6) | fourth
    bytes.push((combined >> 16) & 0xff)
    if (input[index + 2] !== '=' && input[index + 2] !== undefined) bytes.push((combined >> 8) & 0xff)
    if (input[index + 3] !== '=' && input[index + 3] !== undefined) bytes.push(combined & 0xff)
  }
  return Uint8Array.from(bytes)
}

export async function fetch(url: string, init: FetchInit = {}): Promise<FetchResponse> {
  const response = await invoke<NativeFetchResponse>('http.fetch', {
    url,
    method: init.method ?? 'GET',
    headers: init.headers ?? {},
    body: init.body ?? '',
    timeoutMs: init.timeoutMs ?? 30000,
  })
  return {
    url: response.url,
    status: response.status,
    statusText: response.statusText,
    ok: response.status >= 200 && response.status < 300,
    headers: response.headers,
    text: async () => response.bodyText,
    json: async <T = unknown>() => JSON.parse(response.bodyText) as T,
    arrayBuffer: async () => decodeBase64(response.bodyBase64).buffer as ArrayBuffer,
  }
}
