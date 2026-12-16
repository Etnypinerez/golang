/* Lógica de la página de acceso: login, registro y validaciones en cliente.
   Las validaciones del cliente mejoran la UX; la fuente de verdad es el backend. */
(() => {
  if (Auth.token) { location.href = "dashboard.html"; return; }

  const $ = (s, el = document) => el.querySelector(s);
  const $$ = (s, el = document) => [...el.querySelectorAll(s)];
  const alertBox = $("#alert");
  const loginForm = $("#login-form");
  const registerForm = $("#register-form");

  const NAME_RE = /^[A-Za-zÀ-ÖØ-öø-ÿ]+(?:[ '\-][A-Za-zÀ-ÖØ-öø-ÿ]+)*$/;
  const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

  // ---------- UI helpers ----------
  function showAlert(msg, type = "error") {
    alertBox.textContent = msg;
    alertBox.className = `alert ${type}`;
  }
  function hideAlert() { alertBox.className = "alert hidden"; }

  function setFieldError(form, field, msg) {
    const el = $(`[data-error-for="${field}"]`, form);
    const input = form.elements[field];
    if (el) el.textContent = msg || "";
    if (input) input.classList.toggle("invalid", !!msg);
  }
  function clearErrors(form) {
    $$("[data-error-for]", form).forEach((el) => setFieldError(form, el.dataset.errorFor, ""));
  }
  function applyServerErrors(form, err) {
    (err.errors || []).forEach(({ field, message }) => setFieldError(form, field, message));
    showAlert(err.message);
  }
  function setLoading(form, loading, label) {
    const btn = $("button[type=submit]", form);
    btn.disabled = loading;
    if (!btn.dataset.label) btn.dataset.label = btn.textContent;
    btn.textContent = loading ? label : btn.dataset.label;
  }

  function switchTab(name) {
    $$(".tab").forEach((t) => t.classList.toggle("active", t.dataset.tab === name));
    loginForm.classList.toggle("hidden", name !== "login");
    registerForm.classList.toggle("hidden", name !== "register");
    hideAlert();
  }
  $$(".tab").forEach((t) => t.addEventListener("click", () => switchTab(t.dataset.tab)));
  $$("[data-switch]").forEach((a) => a.addEventListener("click", (e) => {
    e.preventDefault(); switchTab(a.dataset.switch);
  }));

  if (new URLSearchParams(location.search).get("expired")) {
    showAlert("Tu sesión expiró. Vuelve a iniciar sesión.", "info");
  }

  // ---------- Validaciones en cliente ----------
  function passwordRules(pw) {
    return { len: pw.length >= 8, upper: /[A-Z]/.test(pw), lower: /[a-z]/.test(pw), digit: /\d/.test(pw) };
  }

  function validateRegister(data) {
    const errors = {};
    ["first_name", "last_name"].forEach((f) => {
      const label = f === "first_name" ? "nombre" : "apellido";
      const v = data[f].trim();
      if (!v) errors[f] = "Este campo es obligatorio";
      else if (v.length < 2) errors[f] = "Debe tener al menos 2 caracteres";
      else if (!NAME_RE.test(v.replace(/\s+/g, " "))) errors[f] = `El ${label} solo puede contener letras, espacios, guiones o apóstrofes`;
    });
    if (!data.email.trim()) errors.email = "Este campo es obligatorio";
    else if (!EMAIL_RE.test(data.email.trim())) errors.email = "Correo electrónico inválido";

    const rules = passwordRules(data.password);
    if (!data.password) errors.password = "Este campo es obligatorio";
    else if (!Object.values(rules).every(Boolean)) errors.password = "La contraseña no cumple los requisitos";

    if (!data.confirm_password) errors.confirm_password = "Este campo es obligatorio";
    else if (data.password !== data.confirm_password) errors.confirm_password = "Las contraseñas no coinciden";
    return errors;
  }

  // Checklist de contraseña en vivo
  const pwInput = registerForm.elements.password;
  const confirmInput = registerForm.elements.confirm_password;
  pwInput.addEventListener("input", () => {
    const rules = passwordRules(pwInput.value);
    $$("#pw-rules li").forEach((li) => li.classList.toggle("ok", rules[li.dataset.rule]));
    if (confirmInput.value) confirmInput.dispatchEvent(new Event("input"));
  });
  confirmInput.addEventListener("input", () => {
    setFieldError(registerForm, "confirm_password",
      confirmInput.value && confirmInput.value !== pwInput.value ? "Las contraseñas no coinciden" : "");
  });

  // Fallback para atajos Ctrl+Alt+Q / Ctrl+Alt+2 (@) cuando un visor/navegador
  // embebido o atajo del sistema intercepta Ctrl+Alt sin disparar inserción de texto.
  function insertAtCursor(input, ch) {
    const start = input.selectionStart ?? input.value.length;
    const end = input.selectionEnd ?? input.value.length;
    input.setRangeText(ch, start, end, "end");
    input.dispatchEvent(new Event("input", { bubbles: true }));
  }
  $$('input[name="email"]').forEach((inp) => {
    inp.addEventListener("keydown", (e) => {
      const isCtrlAlt = (e.ctrlKey && e.altKey) || (typeof e.getModifierState === "function" && e.getModifierState("AltGraph"));
      if (!isCtrlAlt || e.shiftKey || e.metaKey) return;
      // Si el navegador ya resolvió la tecla a "@", dejamos que continúe normal;
      // si la reporta como "q"/"2" (interceptada como atajo Ctrl+Alt), insertamos "@".
      if (e.key === "q" || e.key === "Q" || e.key === "2" || e.code === "KeyQ" || e.code === "Digit2") {
        if (e.key !== "@") {
          e.preventDefault();
          e.stopPropagation();
          insertAtCursor(inp, "@");
        }
      }
    });
  });

  // Disponibilidad del correo en vivo (consulta al backend)
  const emailInput = registerForm.elements.email;
  const emailHint = $("#email-hint");
  const checkEmail = debounce(async () => {
    const email = emailInput.value.trim();
    emailHint.textContent = "";
    emailHint.className = "hint";
    if (!EMAIL_RE.test(email)) return;
    try {
      const { available } = await apiRequest("/auth/check-email", { params: { email }, auth: false });
      emailHint.textContent = available ? "✓ Correo disponible" : "✗ Este correo ya está registrado";
      emailHint.classList.add(available ? "ok" : "bad");
    } catch { /* silencioso: el backend volverá a validar al enviar */ }
  }, 400);
  emailInput.addEventListener("input", () => { setFieldError(registerForm, "email", ""); checkEmail(); });

  // ---------- Envío: registro ----------
  registerForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    hideAlert(); clearErrors(registerForm);
    const data = Object.fromEntries(new FormData(registerForm));
    const errors = validateRegister(data);
    if (Object.keys(errors).length) {
      Object.entries(errors).forEach(([f, m]) => setFieldError(registerForm, f, m));
      return;
    }
    setLoading(registerForm, true, "Creando cuenta…");
    try {
      await apiRequest("/auth/register", {
        method: "POST", auth: false,
        body: { ...data, first_name: data.first_name.trim(), last_name: data.last_name.trim(), email: data.email.trim() },
      });
      // Registro exitoso -> login automático
      const session = await apiRequest("/auth/login", {
        method: "POST", auth: false, body: { email: data.email.trim(), password: data.password },
      });
      Auth.save(session);
      location.href = "dashboard.html";
    } catch (err) {
      if (err.status === 409) setFieldError(registerForm, "email", err.message);
      applyServerErrors(registerForm, err);
    } finally {
      setLoading(registerForm, false);
    }
  });

  // ---------- Envío: login ----------
  loginForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    hideAlert(); clearErrors(loginForm);
    const data = Object.fromEntries(new FormData(loginForm));
    let invalid = false;
    if (!EMAIL_RE.test(data.email.trim())) { setFieldError(loginForm, "email", "Correo electrónico inválido"); invalid = true; }
    if (!data.password) { setFieldError(loginForm, "password", "Este campo es obligatorio"); invalid = true; }
    if (invalid) return;

    setLoading(loginForm, true, "Entrando…");
    try {
      const session = await apiRequest("/auth/login", {
        method: "POST", auth: false, body: { email: data.email.trim(), password: data.password },
      });
      Auth.save(session);
      location.href = "dashboard.html";
    } catch (err) {
      applyServerErrors(loginForm, err);
    } finally {
      setLoading(loginForm, false);
    }
  });
})();
