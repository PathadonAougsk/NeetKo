export type Tag = { id: string, title: string, nsfw: boolean }
export type NovelFields = { title: string, description: string }

export async function getTags(): Promise<Tag[]> {
  const response = await fetch("/api/tag", { credentials: "include" })
  if (!response.ok) throw new Error("Could not load tags")
  return response.json()
}

export async function saveNovel(fields: NovelFields, id?: string): Promise<string> {
  const response = await fetch(id ? `/api/novel/${id}` : "/api/novel", {
    credentials: "include",
    method: id ? "PATCH" : "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(id ? fields : { ...fields, cover_url: "" }),
  })
  if (response.status === 401) throw new Error("Please log in to save your novel.")
  if (!response.ok) throw new Error((await response.text()).trim() || "Could not save your novel.")
  const body: { id: string } = await response.json()
  return body.id
}
