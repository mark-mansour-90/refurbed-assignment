export const API_BASE = "/api";
export const PAGE_SIZE = 6;
export const COLORS = ["green", "silver", "gray", "red", "pink", "orange", "blue", "black", "white"];

export const state = {
  search: "",
  color: "",
  bestseller: false,
  minPrice: 0,
  maxPrice: 5000,
  sort: "",
  offset: 0,
  total: 0,
  items: [],
};

export function hydrateStateFromURL(targetState) {
  const url = new URL(window.location.href);

  targetState.search = (url.searchParams.get("search") || "").trim();
  targetState.color = (url.searchParams.get("color") || "").trim();
  targetState.bestseller = (url.searchParams.get("bestseller") || "").trim() === "true";

  targetState.minPrice = Number(url.searchParams.get("minPrice")) || 0;
  targetState.maxPrice = Number(url.searchParams.get("maxPrice")) || 5000;

  targetState.sort = (url.searchParams.get("sort") || "").trim();
}

export function pushStateToURL(currentState) {
  const url = new URL(window.location.href);

  setOrDelete(url, "search", currentState.search);
  setOrDelete(url, "color", currentState.color);
  setOrDelete(url, "bestseller", currentState.bestseller ? "true" : "");

  // keep URL clean when defaults are used
  setOrDelete(url, "minPrice", currentState.minPrice > 0 ? String(currentState.minPrice) : "");
  setOrDelete(url, "maxPrice", currentState.maxPrice < 5000 ? String(currentState.maxPrice) : "");

  setOrDelete(url, "sort", currentState.sort);

  window.history.pushState({}, "", url);
}

function setOrDelete(url, key, value) {
  if (value) url.searchParams.set(key, value);
  else url.searchParams.delete(key);
}
