// Demo-only gallery and preference policy. Register before the UI enhancement.
document.addEventListener("ui:search-results", event => {
  const { count, status } = event.detail;
  status.textContent = count === 1 ? "1 result" : `${count} results`;
});
document.addEventListener("ui:preference-save", event => {
  const { data, control, respondWith } = event.detail;
  const value = input => input.matches("[role=switch]") ? input.checked : input.value;
  const expected = value(control);
  respondWith((async () => {
    const response = await fetch(event.target.action, {
      method: "POST", body: new URLSearchParams(data), cache: "no-store",
    });
    if (!response.ok || !response.redirected) throw new Error("Save failed");
    const page = new DOMParser().parseFromString(await response.text(), "text/html");
    const saved = page.getElementById(control.id);
    if (!saved || value(saved) !== expected) throw new Error("Save not confirmed");
  })());
});
document.addEventListener("submit", event => {
  const form = event.target;
  if (form.id === "gallery-cookbook") {
    event.preventDefault();
    window.UI.markFormSaved(form);
    window.UI.closeDialog("gallery-edit", "saved");
    return;
  }
  if (!form.closest("[data-demo]")) return;
  event.preventDefault();
  form.querySelector("[data-form-status]").textContent = "Example validated. Nothing was saved.";
});
document.addEventListener("ui:preference-preview", event => {
  if (event.target.id === "material") {
    // Initial preview can run before the public UI API has been initialized.
    document.body.classList.toggle("more-translucent", event.detail.value === "0");
    document.body.classList.toggle("opaque", event.detail.value === "2");
  }
  if (event.target.id === "tab-labels") window.UI?.setTabLabels(event.detail.value);
  if (event.target.id === "compact") {
    document.body.toggleAttribute("data-density", event.detail.value);
    if (event.detail.value) document.body.dataset.density = "compact";
    window.dispatchEvent(new Event("resize"));
  }
  if (event.target.id === "accent") document.body.dataset.accent = event.detail.value;
});
document.addEventListener("DOMContentLoaded", () => {
  for (const button of document.querySelectorAll("[data-demo] button[type=submit]")) button.disabled = false;
  const save = document.querySelector("#gallery-cookbook button[type=submit]");
  if (save && window.UIPresentations) save.disabled = false;
});
document.addEventListener("ui:dialog-result", event => {
  if (!event.target.id.startsWith("gallery-")) return;
  const status = document.querySelector("[data-demo-dialog-status]");
  if (status) status.textContent = event.detail.value ?
    `Example action: ${event.detail.value}. Nothing was saved or deleted.` : "Example cancelled.";
});
document.addEventListener("click", event => {
  const button = event.target.closest("[data-demo-badge]");
  if (!button) return;
  const value = button.dataset.demoBadge;
  const badge = value === "attention" ? {attention: true, label: "Example needs attention"} :
    {count: Number(value), label: `${value} example unread messages`};
  window.UI.setTabBadge("settings", badge);
  document.querySelector("[data-demo-badge-status]").textContent =
    value === "0" ? "Badge cleared." : `Example badge: ${value}.`;
});

if ("serviceWorker" in navigator) {
  navigator.serviceWorker.register("/sw.js").catch(error => {
    console.warn("Offline browsing could not be enabled.", error);
  });
}
