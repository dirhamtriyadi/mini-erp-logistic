import { apiAll } from "@/lib/api";
export type Item = {
  id: number;
  code: string;
  name: string;
  unit: string;
  unit_weight_kg?: number | null;
  active: boolean;
};
export type Expedition = { id: number; name: string };
const cache = new Map<number, { at: number; data: Item[] }>();
export async function itemsFor(userID: number, force = false) {
  const previous = cache.get(userID);
  if (!force && previous && Date.now() - previous.at < 300000)
    return previous.data;
  const data = await apiAll<Item>("/items?active=true");
  cache.set(userID, { at: Date.now(), data });
  return data;
}
export function clearCatalogCache() {
  cache.clear();
}
