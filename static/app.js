const hostLabel = document.getElementById("host-label");
const shortenForm = document.getElementById("shorten-form");
const longUrlInput = document.getElementById("long-url");
const resultBox = document.getElementById("result-box");
const resultCode = document.getElementById("result-code");
const shortLink = document.getElementById("short-link");
const copyBtn = document.getElementById("copy-btn");
const checkStatsBtn = document.getElementById("check-stats-btn");
const errorBox = document.getElementById("error-box");

const statsForm = document.getElementById("stats-form");
const statsCodeInput = document.getElementById("stats-code");
const statsView = document.getElementById("stats-view");
const refreshStatsBtn = document.getElementById("refresh-stats");

const historyList = document.getElementById("history-list");
const clearHistoryBtn = document.getElementById("clear-history");

hostLabel.textContent = window.location.host;

let history = JSON.parse(localStorage.getItem("shortit_history") || "[]");

function saveHistory(item) {
  history = [item, ...history.filter((x) => x.code !== item.code)].slice(0, 8);
  localStorage.setItem("shortit_history", JSON.stringify(history));
  renderHistory();
}

function renderHistory() {
  if (history.length === 0) {
    historyList.innerHTML = `<span class="muted">No links shortened yet.</span>`;
    return;
  }

  historyList.innerHTML = history
    .map(
      (item) => `
      <div class="hist-item">
        <div class="hist-meta">
          <a class="hist-short mono" href="${item.short_url}" target="_blank" rel="noopener noreferrer">${item.short_url}</a>
          <span class="hist-orig mono">${item.original}</span>
        </div>
        <button type="button" class="btn-secondary" data-code="${item.code}">Stats</button>
      </div>`
    )
    .join("");
}

shortenForm.addEventListener("submit", async (e) => {
  e.preventDefault();
  errorBox.classList.add("hidden");

  const original = longUrlInput.value.trim();
  const res = await fetch("/shorten", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ url: original }),
  });

  const text = await res.text();
  if (!res.ok) {
    resultBox.classList.add("hidden");
    errorBox.textContent = text.trim();
    errorBox.classList.remove("hidden");
    return;
  }

  const data = JSON.parse(text);
  resultCode.textContent = data.code;
  shortLink.href = data.short_url;
  shortLink.textContent = data.short_url;
  resultBox.classList.remove("hidden");

  statsCodeInput.value = data.code;
  saveHistory({ code: data.code, short_url: data.short_url, original });
  fetchStats(data.code);
});

copyBtn.addEventListener("click", async () => {
  await navigator.clipboard.writeText(shortLink.textContent);
  copyBtn.textContent = "Copied";
  setTimeout(() => {
    copyBtn.textContent = "Copy";
  }, 1400);
});

checkStatsBtn.addEventListener("click", () => {
  if (resultCode.textContent) {
    statsCodeInput.value = resultCode.textContent;
    fetchStats(resultCode.textContent);
  }
});

async function fetchStats(code) {
  const clean = code.trim().replace(/^.*\//, "");
  if (!clean) return;

  const res = await fetch(`/stats/${encodeURIComponent(clean)}`);
  if (!res.ok) {
    statsView.innerHTML = `<span class="muted">No link found for "${clean}".</span>`;
    return;
  }

  const data = await res.json();
  statsView.innerHTML = `
    <div style="display:flex;justify-content:space-between;align-items:center;">
      <span class="label">Total Clicks</span>
      <span class="code-tag mono">/${clean}</span>
    </div>
    <div class="clicks-count">${data.clicks}</div>
    <div class="orig-url mono">${data.original}</div>
  `;
}

statsForm.addEventListener("submit", (e) => {
  e.preventDefault();
  fetchStats(statsCodeInput.value);
});

refreshStatsBtn.addEventListener("click", () => {
  if (statsCodeInput.value.trim()) fetchStats(statsCodeInput.value);
});

historyList.addEventListener("click", (e) => {
  const code = e.target.dataset.code;
  if (code) {
    statsCodeInput.value = code;
    fetchStats(code);
  }
});

clearHistoryBtn.addEventListener("click", () => {
  history = [];
  localStorage.removeItem("shortit_history");
  renderHistory();
});

renderHistory();