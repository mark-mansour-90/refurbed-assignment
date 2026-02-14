export function formatEuro(value, decimals = 2) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "";
  return `${n.toFixed(decimals).replace(".", ",")} €`;
}

export function escapeHTML(str) {
  return String(str)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

export function debounce(fn, delayMs) {
  let timerId = null;
  return (...args) => {
    clearTimeout(timerId);
    timerId = setTimeout(() => fn(...args), delayMs);
  };
}

export function colorToSwatch(name) {
  switch (String(name).toLowerCase()) {
    case "green":
      return "#0DC636";
    case "silver":
      return "#6D6D6D";
    case "gray":
      return "#9CA3AF";
    case "red":
      return "#F81934";
    case "pink":
      return "#FF66B8";
    case "orange":
      return "#FF7A00";
    case "blue":
      return "#4663FF";
    case "black":
      return "#000000";
    case "white":
      return "#ffffff";
    default:
      return "#E5E7EB";
  }
}
