// Corner-anchored overlays retain native disclosure/navigation semantics.
(() => {
  const overlays = new WeakMap();
  const openOverlays = [];
  const selector = "details.popup, details[data-ui-popover]";
  let nextID = 0, frame;
  const viewport = () => ({
    left: window.visualViewport?.offsetLeft || 0, top: window.visualViewport?.offsetTop || 0,
    width: window.visualViewport?.width || innerWidth, height: window.visualViewport?.height || innerHeight
  });
  function position({trigger, panel, disclosure}) {
    const anchor = disclosure.hasAttribute("data-row-actions-menu") ? disclosure.closest("[data-row-id]")?.querySelector(".ui-swipeout-content") : trigger;
    const view = viewport(), rect = (anchor || trigger).getBoundingClientRect();
    const right = rect.left + rect.width / 2 > view.left + view.width / 2;
    const bottom = rect.top + rect.height / 2 > view.top + view.height / 2;
    const gap = 8;
    panel.style.maxWidth = `${Math.max(0, view.width - gap * 2)}px`;
    panel.style.maxHeight = `${Math.max(0, view.height - gap * 2)}px`;
    const box = {width: panel.offsetWidth, height: panel.offsetHeight};
    const left = Math.max(view.left + gap, Math.min(right ? rect.right - box.width : rect.left, view.left + view.width - box.width - gap));
    const verticalEdge = disclosure.hasAttribute("data-toolbar-overflow") ?
      (bottom ? rect.top - box.height - gap : rect.bottom + gap) :
      (bottom ? rect.bottom - box.height : rect.top);
    const top = Math.max(view.top + gap, Math.min(verticalEdge, view.top + view.height - box.height - gap));
    panel.style.left = `${left}px`;
    panel.style.top = `${top}px`;
    panel.style.right = "auto";
    panel.style.bottom = "auto";
    panel.style.transformOrigin = `${right ? "right" : "left"} ${bottom ? "bottom" : "top"}`;
    panel.dataset.overlayAnchor = `${bottom ? "bottom" : "top"}-${right ? "right" : "left"}`;
  }
  function schedule() {
    if (frame) return;
    frame = requestAnimationFrame(() => {
      frame = undefined;
      for (const overlay of openOverlays) if (isOpen(overlay)) position(overlay);
    });
  }
  function hide(panel) {
    if (panel.hidePopover && panel.matches(":popover-open")) panel.hidePopover();
  }
  function isOpen({disclosure}) {
    return disclosure.isConnected && !disclosure.closest("[hidden]") && disclosure.open &&
      !disclosure.parentElement?.closest("details:not([open])");
  }
  function close(overlay) {
    for (const child of [...openOverlays].reverse()) {
      if (child !== overlay && overlay.panel.contains(child.disclosure)) close(child);
    }
    overlay.disclosure.open = false;
    overlay.trigger.setAttribute("aria-expanded", "false");
    hide(overlay.panel);
    const index = openOverlays.indexOf(overlay);
    if (index >= 0) openOverlays.splice(index, 1);
  }
  function enhance(disclosure) {
    if (overlays.has(disclosure)) return;
    const trigger = disclosure.querySelector(":scope > summary");
    const panel = disclosure.querySelector(":scope > [data-ui-popover-panel], :scope > ul, :scope > nav > ul");
    if (!trigger || !panel) return;
    disclosure.setAttribute("data-ui-overlay-managed", "");
    panel.classList.add("ui-overlay");
    if (panel.showPopover) panel.setAttribute("popover", "manual");
    if (!panel.id) {
      do { panel.id = `ui-overlay-${++nextID}`; } while (document.getElementById(panel.id) !== panel);
    }
    panel.tabIndex = -1;
    trigger.setAttribute("aria-controls", panel.id);
    trigger.setAttribute("aria-expanded", String(disclosure.open));
    const overlay = {disclosure, trigger, panel};
    overlays.set(disclosure, overlay);
    function sync() {
      if (!isOpen(overlay)) {
        close(overlay);
        return;
      }
      trigger.setAttribute("aria-expanded", "true");
      for (const other of [...openOverlays].reverse()) {
        if (other !== overlay && !other.panel.contains(disclosure)) close(other);
      }
      if (!openOverlays.includes(overlay)) openOverlays.push(overlay);
      if (panel.showPopover && !panel.matches(":popover-open")) panel.showPopover();
      position(overlay);
      // Move keyboard focus out of the now-covered trigger into its panel.
      (panel.querySelector("[autofocus], a[href], button:not(:disabled):not([hidden]), input:not(:disabled):not([type=hidden]), select:not(:disabled), summary") || panel).focus({preventScroll: true});
      if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
        panel.animate([{opacity: .4, transform: "scale(.94)"}, {opacity: 1, transform: "scale(1)"}],
          {duration: 180, easing: "cubic-bezier(.2,.8,.2,1)"});
      }
    }
    disclosure.addEventListener("toggle", sync);
    if (typeof ResizeObserver !== "undefined") new ResizeObserver(schedule).observe(panel);
    if (disclosure.open) sync();
  }
  document.querySelectorAll(selector).forEach(enhance);
  new MutationObserver(records => {
    for (const overlay of [...openOverlays].reverse()) {
      if (!isOpen(overlay)) close(overlay);
    }
    for (const record of records) {
      for (const node of record.addedNodes) {
        if (node.matches?.(selector)) enhance(node);
        node.querySelectorAll?.(selector).forEach(enhance);
      }
    }
  }).observe(document.body, {childList: true, subtree: true});

  // Keep the menu open through pointer-up so the dismissal click can be
  // consumed before row handlers, delegated navigation or native activation.
  function activeOverlay(target) {
    const dialog = target.closest("dialog[open]");
    return openOverlays.findLast(overlay => isOpen(overlay) &&
      overlay.disclosure.closest("dialog[open]") === dialog);
  }
  function dismissOutside(event) {
    const overlay = activeOverlay(event.target);
    if (!overlay || overlay.disclosure.contains(event.target)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    close(overlay);
    overlay.trigger.focus({preventScroll: true});
  }
  addEventListener("click", dismissOutside, true);
  addEventListener("auxclick", dismissOutside, true);
  addEventListener("keydown", event => {
    if (event.key !== "Escape" || event.defaultPrevented) return;
    const overlay = activeOverlay(event.target);
    if (!overlay) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    close(overlay);
    overlay.trigger.focus({preventScroll: true});
  }, true);
  addEventListener("resize", schedule, {passive: true});
  addEventListener("scroll", schedule, {passive: true, capture: true});
  window.visualViewport?.addEventListener("resize", schedule);
  window.visualViewport?.addEventListener("scroll", schedule);
  document.fonts?.ready.then(schedule);
})();
