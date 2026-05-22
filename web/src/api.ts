export interface Item {
  id: number
  name: string
  created_at: string
}

export async function getItems(): Promise<Item[]> {
  const res = await fetch('/api/items')
  if (!res.ok) throw new Error('Failed to fetch items')
  return res.json() as Promise<Item[]>
}

export async function createItem(name: string): Promise<Item> {
  const res = await fetch('/api/items', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  })
  if (!res.ok) throw new Error('Failed to create item')
  return res.json() as Promise<Item>
}
