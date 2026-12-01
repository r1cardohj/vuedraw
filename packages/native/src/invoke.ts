export async function invoke<T = unknown>(method: string, payload?: unknown): Promise<T> {
  try {
    const result = await globalThis.__vuedrawNative.invoke(method, JSON.stringify(payload ?? null))
    return JSON.parse(result) as T
  } catch (error) {
    if (error instanceof Error) throw error
    throw new Error(String(error))
  }
}
