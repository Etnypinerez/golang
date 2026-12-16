/* Vista principal: datos de The Cat API consumidos vía backend (rutas protegidas). */
(() => {
  if (!Auth.token) { location.href = "index.html"; return; }

  const $ = (s) => document.querySelector(s);
  const breedsEl = $("#breeds");
  const galleryEl = $("#gallery");
  const searchInput = $("#search");
  const spinner = $("#search-spinner");
  const statusEl = $("#search-status");
  const resultsTitle = $("#results-title");
  const alertEl = $("#dash-alert");
  const modal = $("#breed-modal");
  const modalContent = $("#modal-content");

  const PLACEHOLDER = "data:image/svg+xml;utf8," + encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 70"><rect width="100" height="70" fill="#f1ece4"/><text x="50" y="44" font-size="28" text-anchor="middle">🐱</text></svg>'
  );

  function showError(msg) { alertEl.textContent = msg; alertEl.className = "alert error"; }
  function hideError() { alertEl.className = "alert hidden"; }

  // Fallback de imágenes: algunas referencias son .png en el CDN
  window.imgFallback = (img) => {
    if (img.src.endsWith(".jpg")) img.src = img.src.replace(/\.jpg$/, ".png");
    else img.src = PLACEHOLDER;
  };

  // ---------- Usuario ----------
  async function loadUser() {
    const cached = Auth.user;
    if (cached) $("#user-name").textContent = `Hola, ${cached.first_name} ${cached.last_name}`;
    try {
      const me = await apiRequest("/users/me"); // valida el token contra el backend
      $("#user-name").textContent = `Hola, ${me.first_name} ${me.last_name}`;
    } catch (err) { if (err.status !== 401) showError(err.message); }
  }
  $("#logout").addEventListener("click", () => { Auth.clear(); location.href = "index.html"; });

  // ---------- Razas ----------
  function breedCard(b) {
    return `
      <article class="card breed-card" data-id="${escapeHtml(b.id)}" tabindex="0">
        <img src="${escapeHtml(b.image_url || PLACEHOLDER)}" alt="${escapeHtml(b.name)}" loading="lazy" onerror="imgFallback(this)" />
        <div class="card-body">
          <h4>${escapeHtml(b.name)}</h4>
          <p class="muted small">📍 ${escapeHtml(b.origin || "Origen desconocido")}</p>
          <p class="small clamp">${escapeHtml(b.temperament || [b.coat, b.pattern].filter(Boolean).join(" · "))}</p>
        </div>
      </article>`;
  }

  function skeletons(n) { return Array.from({ length: n }, () => '<div class="card skeleton"></div>').join(""); }

  function renderBreeds(list) {
    breedsEl.innerHTML = list.length
      ? list.map(breedCard).join("")
      : '<p class="empty">No se encontraron razas con ese nombre 😿</p>';
  }

  async function loadAllBreeds() {
    breedsEl.innerHTML = skeletons(8);
    try {
      const breeds = await apiRequest("/cats/breeds", { params: { limit: 100 } });
      resultsTitle.textContent = `Todas las razas (${breeds.length})`;
      renderBreeds(breeds);
    } catch (err) { breedsEl.innerHTML = ""; showError(err.message); }
  }

  // ---------- Búsqueda en tiempo real ----------
  let controller = null;
  const runSearch = debounce(async (q) => {
    if (controller) controller.abort(); // cancela la petición anterior
    if (!q) { statusEl.textContent = ""; loadAllBreeds(); return; }
    controller = new AbortController();
    spinner.classList.remove("hidden");
    hideError();
    const started = performance.now();
    try {
      const results = await apiRequest("/cats/breeds/search", { params: { q }, signal: controller.signal });
      resultsTitle.textContent = `Resultados para “${q}”`;
      statusEl.textContent = `${results.length} resultado(s) · ${Math.round(performance.now() - started)} ms`;
      renderBreeds(results);
    } catch (err) {
      if (err.name === "AbortError") return;
      statusEl.textContent = "";
      showError(err.message);
    } finally {
      spinner.classList.add("hidden");
    }
  }, 350);

  searchInput.addEventListener("input", () => runSearch(searchInput.value.trim()));

  // ---------- Detalle de raza ----------
  function ratingRow(label, value) {
    if (!value) return "";
    return `<div class="rating"><span>${label}</span><span class="stars">${"★".repeat(value)}${"☆".repeat(5 - value)}</span></div>`;
  }

  async function openBreed(id) {
    modalContent.innerHTML = '<div class="modal-loading"><span class="spinner"></span></div>';
    modal.showModal();
    try {
      const [b, images] = await Promise.all([
        apiRequest(`/cats/breeds/${encodeURIComponent(id)}`),
        apiRequest("/cats/images", { params: { breed_id: id, limit: 6 } }),
      ]);
      modalContent.innerHTML = `
        <h2>${escapeHtml(b.name)}</h2>
        <p class="muted">📍 ${escapeHtml(b.origin || "—")} · ⏳ ${escapeHtml(b.life_span || "—")} años · ⚖️ ${escapeHtml(b.weight_kg || "—")} kg</p>
        <p>${escapeHtml(b.description || "")}</p>
        <p class="small"><strong>Temperamento:</strong> ${escapeHtml(b.temperament || "—")}</p>
        ${b.coat ? `<p class="small"><strong>Pelaje:</strong> ${escapeHtml(b.coat)} · <strong>Patrón:</strong> ${escapeHtml(b.pattern || "—")}</p>` : ""}
        <div class="ratings">
          ${ratingRow("Afecto", b.affection_level)}
          ${ratingRow("Energía", b.energy_level)}
          ${ratingRow("Inteligencia", b.intelligence)}
          ${ratingRow("Con niños", b.child_friendly)}
          ${ratingRow("Con perros", b.dog_friendly)}
        </div>
        ${b.wikipedia_url ? `<p><a href="${escapeHtml(b.wikipedia_url)}" target="_blank" rel="noopener">Ver en Wikipedia ↗</a></p>` : ""}
        <div class="grid modal-gallery">
          ${(images.length ? images : [{ url: b.image_url || PLACEHOLDER }])
            .map((i) => `<img src="${escapeHtml(i.url)}" alt="${escapeHtml(b.name)}" loading="lazy" onerror="imgFallback(this)" />`).join("")}
        </div>`;
    } catch (err) {
      modalContent.innerHTML = `<div class="alert error">${escapeHtml(err.message)}</div>`;
    }
  }

  breedsEl.addEventListener("click", (e) => {
    const card = e.target.closest(".breed-card");
    if (card) openBreed(card.dataset.id);
  });
  breedsEl.addEventListener("keydown", (e) => {
    const card = e.target.closest(".breed-card");
    if (card && e.key === "Enter") openBreed(card.dataset.id);
  });
  $("#modal-close").addEventListener("click", () => modal.close());
  modal.addEventListener("click", (e) => { if (e.target === modal) modal.close(); });

  // ---------- Galería aleatoria ----------
  async function loadGallery() {
    galleryEl.innerHTML = skeletons(6);
    try {
      const images = await apiRequest("/cats/images", { params: { limit: 10 } });
      galleryEl.innerHTML = images.map((i) => `
        <figure class="card photo">
          <img src="${escapeHtml(i.url)}" alt="Gato" loading="lazy" onerror="imgFallback(this)" />
          ${i.breeds.length ? `<figcaption>${escapeHtml(i.breeds[0].name)}</figcaption>` : ""}
        </figure>`).join("");
    } catch (err) { galleryEl.innerHTML = ""; showError(err.message); }
  }
  $("#refresh-gallery").addEventListener("click", loadGallery);

  // ---------- Proveedor activo y dato curioso ----------
  async function loadSource() {
    try {
      const s = await apiRequest("/cats/source");
      const badge = $("#source-badge");
      badge.textContent = s.api_key_configured
        ? `Razas: ${s.breeds_provider} · Imágenes: ${s.images_provider}`
        : `Razas: ${s.breeds_provider} (sin API key de The Cat API) · Imágenes: ${s.images_provider}`;
      badge.classList.remove("hidden");
    } catch { /* no crítico */ }
  }
  async function loadFact() {
    try {
      const { fact } = await apiRequest("/cats/fact");
      $("#fact-text").textContent = fact;
      $("#fact-box").classList.remove("hidden");
    } catch { /* no crítico */ }
  }
  $("#new-fact").addEventListener("click", loadFact);

  loadUser();
  loadSource();
  loadFact();
  loadAllBreeds();
  loadGallery();
})();
