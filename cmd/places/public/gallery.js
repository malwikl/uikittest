(() => {
  const list = document.querySelector("[data-gallery-list]");
  if (!list) return;
  const filters = document.querySelector("[data-gallery-filters]");
  const feedback = document.querySelector("[data-gallery-feedback]");
  const previews = new UILists.Previews(list);
  let entries, selected = "all";
  function button(label, handler) {
    const control = document.createElement("button");
    control.type = "button";
    control.textContent = label;
    control.onclick = handler;
    return control;
  }
  function render() {
    filters.replaceChildren();
    for (const [key, label] of [["all", "All"], ["parks", "Parks"], ["museums", "Museums"]]) {
      UILists.addFilter(filters, {
        key, label, active: selected === key,
        count: entries.filter(entry => key === "all" || entry.category === key).length,
        secondary: key === "parks" ? [button("Updates", () => { feedback.textContent = "Park updates selected."; })] : undefined,
        onSelect: () => { selected = key; render(); filters.querySelector("[aria-pressed=true]").focus(); },
      });
    }
    list.replaceChildren();
    previews.clear();
    for (const entry of entries.filter(entry => selected === "all" || entry.category === selected)) {
      const row = document.createElement("article");
      const title = document.createElement("h3");
      title.textContent = entry.title;
      const preview = previews.create({
        id: entry.category + "-details", body: entry.body, extra: entry.notes,
        moreLabel: "More", lessLabel: "Less",
      });
      const remove = button("Remove", () => {
        entries = entries.filter(item => item !== entry);
        feedback.textContent = entry.title + " removed.";
        render();
      });
      remove.dataset.remove = "";
      UILists.swipeRow(row, [title, preview, remove], [
        {side: "right", button: remove, target: "[data-remove]", destructive: true, fullSwipe: "immediate"},
      ]);
      list.append(row);
    }
    previews.schedule();
  }
  function reset() {
    entries = [
      {category: "parks", title: "Lakeside Park", body: "A waterfront trail and picnic area.", notes: "The eastern path is accessible from the main entrance."},
      {category: "museums", title: "City Museum", body: "Local history and rotating exhibits."},
    ];
    selected = "all";
    render();
  }
  document.querySelector("[data-gallery-reset]").onclick = reset;
  reset();
})();
