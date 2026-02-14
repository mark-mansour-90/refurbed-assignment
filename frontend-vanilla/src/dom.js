import { escapeHTML, formatEuro, colorToSwatch } from "./utils.js";

export function getEls() {
  return {
    grid: document.getElementById("grid"),
    loadMoreBtn: document.getElementById("loadMoreBtn"),
    errorBox: document.getElementById("errorBox"),
    cacheMeta: document.getElementById("cacheMeta"),
    resultsMeta: document.getElementById("resultsMeta"),
    loading: document.getElementById("loading"),
    emptyState: document.getElementById("emptyState"),
    emptyClearBtn: document.getElementById("emptyClearBtn"),

    searchInput: document.getElementById("searchInput"),
    colorSelect: document.getElementById("colorSelect"),
    bestsellerToggle: document.getElementById("bestsellerToggle"),
    minPriceLabel: document.getElementById("minPriceLabel"),
    maxPriceLabel: document.getElementById("maxPriceLabel"),
    rangeMin: document.getElementById("rangeMin"),
    rangeMax: document.getElementById("rangeMax"),
    rangeFill: document.getElementById("rangeFill"),
    sortSelect: document.getElementById("sortSelect"),
    resetBtn: document.getElementById("resetBtn"),
  };
}

export function renderColorOptions(selectEl, colors) {
  const current = selectEl.value;
  const options = ["", ...colors.slice().sort()];

  selectEl.innerHTML = options
    .map((val) => `<option value="${val}">${val ? val : "All"}</option>`)
    .join("");

  selectEl.value = options.includes(current) ? current : "";
}

export function syncControlsFromState(els, state) {
  els.searchInput.value = state.search;
  els.colorSelect.value = state.color;
  els.bestsellerToggle.checked = state.bestseller;

  els.rangeMin.value = String(state.minPrice);
  els.rangeMax.value = String(state.maxPrice);

  updateSliderFill(els, state);
  updatePriceLabels(els, state);

  els.sortSelect.value = state.sort;
}

export function updatePriceLabels(els, state) {
  els.minPriceLabel.textContent = formatEuro(state.minPrice, 0);
  els.maxPriceLabel.textContent = formatEuro(state.maxPrice, 0);
}

export function updateSliderFill(els, state) {
  const min = state.minPrice;
  const max = state.maxPrice;

  const minAttr = Number(els.rangeMin.min);
  const maxAttr = Number(els.rangeMax.max);

  const left = ((min - minAttr) / (maxAttr - minAttr)) * 100;
  const right = ((max - minAttr) / (maxAttr - minAttr)) * 100;

  els.rangeFill.style.left = `${left}%`;
  els.rangeFill.style.width = `${right - left}%`;
}

export function updateThumbZIndex(els, state) {
  if (state.minPrice > Number(els.rangeMin.max) * 0.8) {
    els.rangeMin.style.zIndex = 5;
  } else {
    els.rangeMin.style.zIndex = 3;
  }
  els.rangeMax.style.zIndex = 4;
}

export function renderMeta(els, total) {
  els.resultsMeta.textContent = `${total} products found`;
}

export function updateLoadMore(els, renderedCount, total) {
  const canLoadMore = renderedCount < total;
  els.loadMoreBtn.hidden = !canLoadMore || total === 0;
  els.loadMoreBtn.disabled = !canLoadMore;
}

export function renderGrid(els, items) {
  const fragment = document.createDocumentFragment();
  for (const p of items) fragment.appendChild(renderCard(p));
  els.grid.innerHTML = "";
  els.grid.appendChild(fragment);
}

function renderCard(product) {
  const el = document.createElement("article");
  el.className = "card";
  el.setAttribute("role", "listitem");

  const imgURL = product.image_url || "";
  const hasDiscount = Number(product.discount_percent) > 0;

  const price = Number(product.price);
  const discount = Number(product.discount_percent);

  const basePrice = hasDiscount ? price / (1 - discount / 100) : price;

  const dots = (product.colors || [])
    .map((c) => {
      const swatch = colorToSwatch(c);
      const ring = String(c).toLowerCase() === "white" ? " dot--ring" : "";
      return `<span class="dot${ring}" style="background:${swatch}" title="${escapeHTML(c)}" aria-label="${escapeHTML(c)}"></span>`;
    })
    .join("");

  el.innerHTML = `
    <div class="cardMedia">
      ${product.bestseller ? `<div class="tagBestseller">Bestseller</div>` : ``}
      ${hasDiscount ? `<div class="badgeDiscount">-${discount}%</div>` : ``}

      <div class="imageFrame">
        ${
          imgURL
            ? `<img src="${escapeHTML(imgURL)}" alt="${escapeHTML(product.name)}" loading="lazy" />`
            : `<div style="color:#9CA3AF;font-weight:800;">No image</div>`
        }
      </div>
    </div>

    <div class="cardBody">
      <h2 class="cardTitle">${escapeHTML(product.name)}</h2>

      <div class="dotsRow" aria-label="Available colors">
        ${dots}
      </div>

      <div class="priceRow">
        <div class="price">${formatEuro(price)}</div>
        ${hasDiscount ? `<div class="priceOld">${formatEuro(basePrice)}</div>` : ``}
      </div>
    </div>
  `;

  return el;
}

export function setLoading(els, isLoading) {
  els.loading.hidden = !isLoading;
}

export function setError(els, message) {
  if (!message) {
    els.errorBox.hidden = true;
    els.errorBox.textContent = "";
    return;
  }
  els.errorBox.hidden = false;
  els.errorBox.textContent = message;
}

export function showEmptyState(els) {
  els.emptyState.hidden = false;
  els.grid.innerHTML = "";
}

export function hideEmptyState(els) {
  els.emptyState.hidden = true;
}

export function clearGrid(els) {
  els.grid.innerHTML = "";
}
