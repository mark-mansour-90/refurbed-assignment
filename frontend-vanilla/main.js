import { API_BASE, PAGE_SIZE, COLORS, state, hydrateStateFromURL, pushStateToURL } from "./src/state.js";
import { fetchProducts } from "./src/api.js";
import {
  getEls,
  renderColorOptions,
  renderGrid,
  renderMeta,
  updateLoadMore,
  setLoading,
  setError,
  showEmptyState,
  hideEmptyState,
  clearGrid,
  updatePriceLabels,
  updateSliderFill,
  updateThumbZIndex,
  syncControlsFromState,
} from "./src/dom.js";
import { debounce } from "./src/utils.js";

const els = getEls();

init();

function init() {
  renderColorOptions(els.colorSelect, COLORS);
  hydrateStateFromURL(state);
  syncControlsFromState(els, state);

  wireEvents();
  fetchFirstPage();

  window.addEventListener("popstate", () => {
    hydrateStateFromURL(state);
    syncControlsFromState(els, state);
    fetchFirstPage();
  });
}

function wireEvents() {
  els.searchInput.addEventListener(
    "input",
    debounce(() => {
      state.search = els.searchInput.value.trim();
      resetAndFetch(true);
    }, 300),
  );

  els.colorSelect.addEventListener("change", () => {
    state.color = els.colorSelect.value;
    resetAndFetch(true);
  });

  els.bestsellerToggle.addEventListener("change", () => {
    state.bestseller = els.bestsellerToggle.checked;
    resetAndFetch(true);
  });

  // Slider: update UI on input, fetch on change
  els.rangeMin.addEventListener("input", () => {
    const min = Number(els.rangeMin.value);
    const max = Number(els.rangeMax.value);

    state.minPrice = Math.min(min, max);
    els.rangeMin.value = String(state.minPrice);

    updateSliderFill(els, state);
    updatePriceLabels(els, state);
    updateThumbZIndex(els, state);
  });

  els.rangeMin.addEventListener("change", () => resetAndFetch(true));

  els.rangeMax.addEventListener("input", () => {
    const min = Number(els.rangeMin.value);
    const max = Number(els.rangeMax.value);

    state.maxPrice = Math.max(max, min);
    els.rangeMax.value = String(state.maxPrice);

    updateSliderFill(els, state);
    updatePriceLabels(els, state);
    updateThumbZIndex(els, state);
  });

  els.rangeMax.addEventListener("change", () => resetAndFetch(true));

  els.sortSelect.addEventListener("change", () => {
    state.sort = els.sortSelect.value;
    resetAndFetch(true);
  });

  els.resetBtn.addEventListener("click", clearAllFilters);
  els.emptyClearBtn.addEventListener("click", clearAllFilters);

  els.loadMoreBtn.addEventListener("click", fetchNextPage);
}

function clearAllFilters() {
  state.search = "";
  state.color = "";
  state.bestseller = false;
  state.minPrice = 0;
  state.maxPrice = 5000;
  state.sort = "";
  state.offset = 0;

  syncControlsFromState(els, state);
  resetAndFetch(true);
}

async function fetchFirstPage() {
  state.offset = 0;
  state.items = [];
  clearGrid(els);
  await fetchAndRender({ append: false });
}

async function fetchNextPage() {
  if (state.items.length >= state.total) return;
  state.offset += PAGE_SIZE;
  await fetchAndRender({ append: true });
}

function resetAndFetch(pushURL) {
  state.offset = 0;
  state.items = [];
  clearGrid(els);
  if (pushURL) pushStateToURL(state);
  fetchAndRender({ append: false });
}

async function fetchAndRender({ append }) {
  setError(els, "");
  setLoading(els, true);
  els.loadMoreBtn.disabled = true;
  hideEmptyState(els);

  try {
    const result = await fetchProducts({
      apiBase: API_BASE,
      pageSize: PAGE_SIZE,
      state,
    });

    if (result.cacheUpdatedAt) {
      els.cacheMeta.textContent = `Cache updated: ${new Date(result.cacheUpdatedAt).toLocaleString()}`;
    }

    state.total = result.total;
    if (!append) state.items = [];
    state.items = state.items.concat(result.items);

    renderGrid(els, state.items);
    renderMeta(els, state.total);
    updateLoadMore(els, state.items.length, state.total);

    if (state.total === 0) showEmptyState(els);
  } catch (err) {
    setError(els, err?.message || "Something went wrong");
    els.loadMoreBtn.hidden = true;
  } finally {
    setLoading(els, false);
    els.loadMoreBtn.disabled = false;
  }
}
