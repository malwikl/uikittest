// Measured, opt-in action overflow: move the actual controls, never clone handlers.
(() => {
  for (const toolbar of document.querySelectorAll("[data-ui-toolbar]")) {
    const actions = toolbar.querySelector(":scope > .toolbar-actions");
    const search = toolbar.querySelector(":scope > .search");
    const title = toolbar.querySelector(":scope > .toolbar-title");
    const leading = toolbar.querySelector(":scope > .toolbar-leading");
    const overflow = actions?.querySelector(":scope > [data-toolbar-overflow]");
    const menu = overflow?.querySelector("[data-toolbar-overflow-items]");
    if (!actions || !overflow || !menu) continue;
    // Keep keyboard order aligned with the visual Search → actions order.
    if (search && actions.nextElementSibling === search) {
      const focused = document.activeElement;
      actions.before(search);
      if (search.contains(focused)) focused.focus({preventScroll: true});
    }
    const more = overflow.querySelector("summary");
    const label = more.getAttribute("aria-label");
    const status = document.createElement("output");
    status.className = "ui-toolbar-status";
    more.append(status);
    const leadingActions = [...leading?.querySelectorAll(":scope > [data-toolbar-overflowable]") || []];
    const items = [...leadingActions, ...actions.children].filter(node => node !== overflow).map((node, index) => {
      const slot = document.createComment("toolbar action");
      node.after(slot);
      return {node, slot, index, wrapper: document.createElement("li"), width: 44, font: parseFloat(getComputedStyle(toolbar).fontSize)};
    });
    let frame;
    function fit() {
      frame = undefined;
      if (toolbar.hasAttribute("data-reorder-mode")) {
        for (const {node} of items) if (node.matches("details[open]")) node.open = false;
        overflow.open = false;
        overflow.hidden = true;
        toolbar.removeAttribute("data-title-hidden");
        return;
      }
      const focused = document.activeElement;
      // Measure home controls in place. Never reparent an open submenu just to measure.
      const style = getComputedStyle(toolbar), font = parseFloat(style.fontSize), gap = parseFloat(style.columnGap) || 8;
      for (const item of items) {
        if (item.node.hidden) item.width = 0;
        else if (item.node.parentElement !== item.wrapper) item.width = item.node.getBoundingClientRect().width;
        else if (item.font !== font) item.width *= font / item.font;
        item.font = font;
      }
      const fixedLeading = [...leading?.children || []].filter(node => !leadingActions.includes(node) && !node.hidden);
      const leadingWidth = fixedLeading.reduce((sum, node) => sum + node.getBoundingClientRect().width, 0) + Math.max(0, fixedLeading.length - 1) * gap;
      const available = toolbar.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
      const searchWidth = search ? search.open ? Math.min(12 * font, Math.max(100, available - leadingWidth - 60)) : 44 : 0;
      const budget = available - leadingWidth - searchWidth - gap * 3;
      let shown = items.filter(item => item.width > 0);
      const hidden = [];
      const used = () => shown.reduce((sum, item) => sum + item.width, 0) + Math.max(0, shown.length - 1) * gap + (hidden.length ? 44 + gap : 0);
      const candidates = [...shown].filter(item => !item.node.hasAttribute("data-toolbar-never-overflow")).sort((a, b) =>
        Number(a.node.dataset.toolbarPriority || 0) - Number(b.node.dataset.toolbarPriority || 0) || b.index - a.index);
      while (used() > budget - 4 && candidates.length) {
        const item = candidates.shift();
        shown = shown.filter(other => other !== item);
        hidden.push(item);
      }
      for (const item of hidden.sort((a, b) => a.index - b.index)) {
        if (item.node.parentElement !== item.wrapper) {
          if (item.node.matches("details[open]")) item.node.open = false;
          item.wrapper.append(item.node);
        }
        if (item.wrapper.parentElement !== menu) menu.append(item.wrapper);
      }
      for (const item of shown) {
        if (item.node.parentElement === item.wrapper) {
          if (item.node.matches("details[open]")) item.node.open = false;
          item.slot.before(item.node);
        }
        item.wrapper.remove();
      }
      overflow.hidden = hidden.length === 0;
      if (overflow.hidden) overflow.open = false;
      const running = hidden.map(item => item.node.dataset.toolbarStatus).filter(Boolean).join(" · ");
      status.textContent = running;
      more.setAttribute("aria-label", running ? `${label} · ${running}` : label);
      toolbar.toggleAttribute("data-title-hidden", available - leadingWidth - searchWidth - used() - gap * 3 < 48);
      if (focused && document.activeElement !== focused && focused.isConnected) {
        const hiddenItem = hidden.find(item => item.node.contains(focused));
        if (hiddenItem && !overflow.open) more.focus({preventScroll: true});
        else {
          const moved = shown.find(item => item.node.contains(focused));
          const target = moved?.node.matches("details:not([open])") ? moved.node.querySelector("summary") : focused;
          target?.focus({preventScroll: true});
        }
      }
      if (title) title.style.minWidth = "0";
    }
    function schedule() { if (!frame) frame = requestAnimationFrame(fit); }
    new ResizeObserver(schedule).observe(toolbar);
    new MutationObserver(records => {
      if (records.some(record => record.target !== overflow)) schedule();
    }).observe(actions, {subtree: true, attributes: true,
      attributeFilter: ["data-toolbar-status", "data-toolbar-priority", "hidden"]});
    search?.addEventListener("toggle", schedule);
    document.addEventListener("ui:reorder-mode", () => {
      toolbar.toggleAttribute("data-reorder-mode", !!document.querySelector("[data-reorderable][data-reordering]"));
      schedule();
    });
    addEventListener("resize", schedule, {passive: true});
    document.fonts?.ready.then(schedule);
    document.fonts?.addEventListener("loadingdone", schedule);
    fit();
  }
})();
