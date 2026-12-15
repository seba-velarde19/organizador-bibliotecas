const API = (location.protocol === "file:" ? "http://localhost:8080" : "") + "/api/books";

const $ = (id) => document.getElementById(id);
const form = $("book-form");

async function request(url, options = {}) {
  const res = await fetch(url, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  if (res.status === 204) return null;
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || `Error ${res.status}`);
  return data;
}

function escapeHTML(s) {
  return String(s ?? "").replace(/[&<>"']/g, (c) =>
    ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

async function loadBooks() {
  const params = new URLSearchParams();
  if ($("f-title").value) params.set("title", $("f-title").value);
  if ($("f-author").value) params.set("author", $("f-author").value);
  if ($("f-available").value) params.set("available", $("f-available").value);

  try {
    const books = await request(`${API}?${params}`);
    renderBooks(books);
  } catch (err) {
    $("books").innerHTML = `<tr><td colspan="6" class="error">No se pudo cargar: ${escapeHTML(err.message)}</td></tr>`;
  }
  loadStats();
}

async function loadStats() {
  try {
    const all = await request(API);
    const available = all.filter((b) => b.available).length;
    $("stats").textContent = `${all.length} libros · ${available} disponibles · ${all.length - available} prestados`;
  } catch {}
}

function renderBooks(books) {
  $("empty").hidden = books.length > 0;
  $("books").innerHTML = books.map((b) => `
    <tr>
      <td>${escapeHTML(b.title)}</td>
      <td>${escapeHTML(b.author)}</td>
      <td>${escapeHTML(b.genre)}</td>
      <td>${b.year || ""}</td>
      <td><span class="badge ${b.available ? "ok" : "out"}">${b.available ? "Disponible" : "Prestado"}</span></td>
      <td class="row-actions">
        <button class="small secondary" data-action="toggle" data-id="${b.id}" data-available="${b.available}">
          ${b.available ? "Prestar" : "Devolver"}
        </button>
        <button class="small secondary" data-action="edit" data-id="${b.id}">Editar</button>
        <button class="small danger" data-action="delete" data-id="${b.id}">Borrar</button>
      </td>
    </tr>`).join("");
}

function resetForm() {
  form.reset();
  $("book-id").value = "";
  $("available").checked = true;
  $("form-title").textContent = "Agregar libro";
  $("cancel-btn").hidden = true;
  $("form-error").textContent = "";
}

async function startEdit(id) {
  const b = await request(`${API}/${id}`);
  $("book-id").value = b.id;
  $("title").value = b.title;
  $("author").value = b.author;
  $("genre").value = b.genre;
  $("year").value = b.year || "";
  $("available").checked = b.available;
  $("form-title").textContent = "Editar libro";
  $("cancel-btn").hidden = false;
  $("title").focus();
}

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  const id = $("book-id").value;
  const body = JSON.stringify({
    title: $("title").value,
    author: $("author").value,
    genre: $("genre").value,
    year: Number($("year").value) || 0,
    available: $("available").checked,
  });
  try {
    await request(id ? `${API}/${id}` : API, { method: id ? "PUT" : "POST", body });
    resetForm();
    loadBooks();
  } catch (err) {
    $("form-error").textContent = err.message;
  }
});

$("cancel-btn").addEventListener("click", resetForm);

$("books").addEventListener("click", async (e) => {
  const btn = e.target.closest("button[data-action]");
  if (!btn) return;
  const id = btn.dataset.id;
  try {
    if (btn.dataset.action === "edit") return startEdit(id);
    if (btn.dataset.action === "delete") {
      if (!confirm("¿Borrar este libro?")) return;
      await request(`${API}/${id}`, { method: "DELETE" });
    }
    if (btn.dataset.action === "toggle") {
      const available = btn.dataset.available !== "true";
      await request(`${API}/${id}/availability`, { method: "PATCH", body: JSON.stringify({ available }) });
    }
    loadBooks();
  } catch (err) {
    alert(err.message);
  }
});

let debounce;
for (const id of ["f-title", "f-author", "f-available"]) {
  $(id).addEventListener("input", () => {
    clearTimeout(debounce);
    debounce = setTimeout(loadBooks, 250);
  });
}

loadBooks();
