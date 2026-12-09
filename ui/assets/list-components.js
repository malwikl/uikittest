(() => {
  function element(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text) node.textContent = text;
    return node;
  }

  function addFilter(bar, {key, label, count, active, secondary, onSelect}) {
    const button = element("button", "ui-list-filter", `${label} (${count})`);
    button.type = "button";
    button.dataset.uiFilterKey = key;
    button.setAttribute("aria-pressed", String(active));
    button.onclick = onSelect;
    if (secondary) {
      const group = element("div", "ui-list-filter-pair");
      group.append(button, ...secondary);
      bar.append(group);
    } else {
      bar.append(button);
    }
    return button;
  }

  function filterMenu({id, label, title, icon, active}) {
    const control = element("button", "ui-list-side-action");
    control.type = "button";
    control.title = title;
    control.classList.toggle("is-active", active);
    control.setAttribute("aria-label", label);
    control.setAttribute("popovertarget", id);
    const ns = "http://www.w3.org/2000/svg";
    const graphic = document.createElementNS(ns, "svg");
    const use = document.createElementNS(ns, "use");
    graphic.setAttribute("class", "icon");
    graphic.setAttribute("aria-hidden", "true");
    use.setAttribute("href", "/ui/icons.svg#" + icon);
    graphic.append(use);
    control.append(graphic);
    const options = element("div", "ui-list-filter-menu");
    options.id = id;
    options.setAttribute("popover", "auto");
    options.setAttribute("role", "group");
    options.setAttribute("aria-label", label);
    options.addEventListener("beforetoggle", event => {
      if (event.newState !== "open") return;
      const rect = control.getBoundingClientRect();
      const below = window.innerHeight - rect.bottom;
      const above = below < 255 && rect.top > below;
      options.style.left = `clamp(8px, ${rect.left}px, calc(100% - 12rem - 8px))`;
      options.style.top = above ? "auto" : `${rect.bottom + 4}px`;
      options.style.bottom = above ? `${window.innerHeight - rect.top + 4}px` : "auto";
      options.style.maxHeight = `${Math.max(0, (above ? rect.top : below) - 12)}px`;
    });
    return {control, options};
  }

  function swipeRow(row, children, actions) {
    row.classList.add("ui-swipeout");
    row.dataset.swipeout = "";
    const container = element("div", "ui-swipeout-container");
    for (const {side, button, target, destructive, fullSwipe = "reveal"} of actions) {
      const panel = element("div", "ui-swipeout-actions");
      panel.dataset.swipeoutActions = "";
      panel.dataset.swipeoutSide = side;
      panel.inert = true;
      panel.setAttribute("aria-hidden", "true");
      const action = element("button", destructive ? "ui-swipeout-destructive" : "", button.textContent);
      action.type = "button";
      if (fullSwipe !== "reveal") action.dataset.swipeoutOverswipe = "";
      if (fullSwipe === "confirm") action.dataset.swipeoutTarget = target;
      else action.dataset.swipeoutImmediate = target;
      panel.append(action);
      container.append(panel);
    }
    const content = element("div", "ui-swipeout-content ui-list-row-content");
    content.append(...children);
    container.append(content);
    row.append(container);
  }

  class Previews {
    constructor(list) {
      this.entries = [];
      if (typeof ResizeObserver !== "undefined") {
        this.observer = new ResizeObserver(() => this.schedule());
        this.observer.observe(list);
      }
      document.fonts?.ready.then(() => this.schedule());
    }
    clear() {
      cancelAnimationFrame(this.frame);
      this.entries = [];
    }
    create({id, body, extra, expanded, moreLabel, lessLabel, onToggle}) {
      const preview = element("p", "ui-list-preview");
      const text = document.createTextNode(body);
      const full = element("div", "ui-list-full");
      full.id = id;
      full.append(element("p", "", body));
      if (extra) full.append(element("pre", "ui-list-longtext", extra));
      const more = element("button", "ui-list-disclosure", `… ${moreLabel}`);
      const less = element("button", "ui-list-disclosure", lessLabel);
      for (const button of [more, less]) {
        button.type = "button";
        button.setAttribute("aria-controls", id);
      }
      const entry = {preview, full, text, more, less, body, extra, expanded};
      more.onclick = () => {
        entry.expanded = true;
        this.layout(entry);
        less.focus();
        onToggle?.(true);
      };
      less.onclick = () => {
        entry.expanded = false;
        this.layout(entry);
        more.focus();
        onToggle?.(false);
      };
      preview.append(text, more);
      full.append(less);
      preview.hidden = expanded;
      full.hidden = !expanded;
      more.hidden = true;
      const wrapper = element("div");
      wrapper.append(preview, full);
      this.entries.push(entry);
      return wrapper;
    }
    schedule() {
      cancelAnimationFrame(this.frame);
      this.frame = requestAnimationFrame(() => this.entries.forEach(entry => this.layout(entry)));
    }
    layout({preview, full, text, more, less, body, extra, expanded}) {
      const wasHidden = preview.hidden;
      preview.hidden = false;
      if (!preview.clientWidth) {
        preview.hidden = wasHidden;
        return;
      }
      const limit = 2 * parseFloat(getComputedStyle(preview).lineHeight) + 1;
      text.nodeValue = body;
      more.hidden = true;
      const expandable = Boolean(extra?.trim()) || preview.scrollHeight > limit;
      less.hidden = !expandable;
      preview.hidden = expandable && expanded;
      full.hidden = !preview.hidden;
      more.setAttribute("aria-expanded", "false");
      less.setAttribute("aria-expanded", "true");
      if (!expandable || expanded) return;
      more.hidden = false;
      const chars = typeof Intl.Segmenter === "function"
        ? Array.from(new Intl.Segmenter().segment(body), part => part.segment)
        : Array.from(body);
      let low = 0, high = chars.length;
      while (low < high) {
        const mid = Math.ceil((low + high) / 2);
        text.nodeValue = chars.slice(0, mid).join("").trimEnd() + " ";
        if (preview.scrollHeight <= limit) low = mid;
        else high = mid - 1;
      }
      text.nodeValue = chars.slice(0, low).join("").trimEnd() + " ";
    }
  }

  window.UILists = Object.freeze({addFilter, filterMenu, swipeRow, Previews});
})();
