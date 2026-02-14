export async function fetchProducts({ apiBase, pageSize, state }) {
  const params = new URLSearchParams();
  params.set("offset", String(state.offset));
  params.set("limit", String(pageSize));

  if (state.search) params.set("search", state.search);
  if (state.color) params.set("color", state.color);
  if (state.bestseller) params.set("bestseller", "true");
  if (state.minPrice > 0) params.set("minPrice", String(state.minPrice));
  if (state.maxPrice < 5000) params.set("maxPrice", String(state.maxPrice));
  if (state.sort) params.set("sort", state.sort);

  const url = `${apiBase}/products?${params.toString()}`;

  const res = await fetch(url);
  if (!res.ok) throw new Error(`Request failed (${res.status})`);

  const cacheUpdatedAt = res.headers.get("X-Cache-Updated-At") || "";

  const data = await res.json();
  // expected: { total: number, items: Product[] }
  return {
    total: Number(data.total) || 0,
    items: Array.isArray(data.items) ? data.items : [],
    cacheUpdatedAt,
  };
}
