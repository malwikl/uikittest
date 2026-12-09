// Pure history/link policy tests; layout and gestures still require a browser.
import vm from "node:vm";

const source = await Deno.readTextFile(new URL("./assets/navigation.js", import.meta.url));
let sequence = 0;
const assert = (condition, message) => { if (!condition) throw new Error(message); };

function harness(path = "/", options = {}) {
  const listeners = new Map(), documentListeners = new Map();
  const listen = map => (name, callback) => {
    if (!map.has(name)) map.set(name, []);
    map.get(name).push(callback);
  };
  const emit = (map, name, event = {}) => { for (const callback of map.get(name) || []) callback(event); };
  const storage = options.storage || new Map();
  const context = {
    console, URL, WeakMap, Object, Map, Set, JSON, Math, Date,
    crypto: {randomUUID: () => `test-${++sequence}`},
    location: new URL(path, "https://app.test"),
    scrollX: 0, scrollY: 0,
    addEventListener: listen(listeners),
    requestAnimationFrame(callback) { callback(); },
    scrollTo(x, y) { context.scrollX = x; context.scrollY = y; },
    performance: {getEntriesByType: () => [{type: options.type || "navigate"}]},
    matchMedia: () => ({matches: false}),
    MutationObserver: class { observe() {} },
    Node: {ELEMENT_NODE: 1},
    sessionStorage: {
      getItem: key => storage.get(key) || null,
      setItem: (key, value) => storage.set(key, value),
      removeItem: key => storage.delete(key),
    },
    document: {
      referrer: options.referrer || "",
      activeElement: {id: ""},
      addEventListener: listen(documentListeners),
      querySelectorAll: selector => selector === "[data-ui-scroll-key]" ? (options.panes || []) : [],
      querySelector: () => null,
      getElementById: () => null,
    },
  };
  const entries = [{url: context.location.href, state: options.state || null}];
  let index = 0;
  context.history = {
    get state() { return entries[index].state; },
    get length() { return options.historyLength || entries.length; },
    pushState(state, _title, url) {
      entries.splice(index + 1);
      entries.push({state, url: new URL(url, context.location).href});
      index++;
      context.location = new URL(entries[index].url);
    },
    replaceState(state, _title, url) {
      entries[index] = {state, url: url ? new URL(url, context.location).href : context.location.href};
      context.location = new URL(entries[index].url);
    },
    back() {
      if (!index) return;
      context.location = new URL(entries[--index].url);
      emit(listeners, "popstate", {state: entries[index].state});
    },
  };
  context.window = context;
  vm.createContext(context);
  vm.runInContext(source, context);
  return {
    context, storage,
    stack: () => JSON.parse(storage.get("ui-navigation-stack")),
    windowEvent: (name, event) => emit(listeners, name, event),
    documentEvent: (name, event) => emit(documentListeners, name, event),
    click(link) {
      const event = {button: 0, target: {closest: selector => selector === "a[data-ui-back]" && !link.back ? null : link},
        defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }};
      emit(documentListeners, "click", event);
      return event;
    },
  };
}

function anchor(href, back = false) {
  const attributes = new Map();
  const relations = new Set();
  return {
    href, back,
    get target() { return attributes.get("target") || ""; },
    set target(value) { attributes.set("target", value); },
    relList: {add: (...values) => values.forEach(value => relations.add(value))},
    getAttribute: name => attributes.get(name) ?? null,
    setAttribute: (name, value) => attributes.set(name, value),
    removeAttribute: name => attributes.delete(name),
    hasAttribute: name => attributes.has(name),
    relations,
  };
}

Deno.test("direct links keep their Back fallback", () => {
  const h = harness("/detail");
  assert(!h.click(anchor("https://app.test/parent", true)).defaultPrevented, "deep-link fallback was intercepted");
});

Deno.test("Back follows entries and restores query, scroll, and application state", () => {
  const h = harness();
  h.context.history.pushState({custom: 42}, "", "/list?q=tomato");
  h.context.scrollY = 160;
  h.context.history.pushState({other: true}, "", "/settings");
  assert(h.click(anchor("https://app.test/wrong-parent", true)).defaultPrevented, "Back did not use history");
  assert(h.context.location.pathname === "/list" && h.context.location.search === "?q=tomato", "Back lost the previous URL");
  assert(h.context.scrollY === 160, "Back lost scroll position");
  assert(h.context.history.state.custom === 42, "application state was overwritten");
  assert(h.stack().index === 1, "stack cursor was not restored");
});

Deno.test("replaceState preserves entry identity while updating filters", () => {
  const h = harness("/list");
  const before = h.context.history.state.__uiNavigation;
  h.context.history.replaceState(null, "", "/list?q=changed");
  assert(h.context.history.state.__uiNavigation === before, "replaceState created a new stack entry");
  assert(h.stack().entries.length === 1 && h.stack().entries[0].url.endsWith("?q=changed"), "replacement URL was not recorded");
});

Deno.test("Back restores independent pane scroll without moving hidden panes", () => {
  const master = {dataset: {uiScrollKey: "master"}, scrollLeft: 12, scrollTop: 437, getClientRects: () => [1]};
  const hidden = {dataset: {uiScrollKey: "hidden"}, scrollLeft: 0, scrollTop: 99, getClientRects: () => []};
  const h = harness("/list?q=soup", {panes: [master, hidden]});
  h.context.history.pushState(null, "", "/detail");
  master.scrollTop = 0;
  hidden.scrollTop = 5;
  h.context.history.back();
  assert(master.scrollTop === 437 && master.scrollLeft === 12, "pane scroll was not restored");
  assert(hidden.scrollTop === 5, "hidden pane was changed");
  master.scrollTop = 0;
  h.documentEvent("ui:view-ready");
  assert(master.scrollTop === 437, "replacement DOM did not restore pane scroll");
});

Deno.test("repeated URLs keep distinct entries and forward branches are pruned", () => {
  const h = harness("/list");
  h.context.history.pushState(null, "", "/detail");
  h.context.history.pushState(null, "", "/list");
  h.context.history.back();
  h.context.history.pushState(null, "", "/other");
  const stack = h.stack();
  assert(stack.entries.length === 3 && stack.entries[2].url.endsWith("/other"), "old forward branch survived");
  assert(new Set(stack.entries.map(entry => entry.id)).size === 3, "entries did not have stable unique identities");
});

Deno.test("cross-document traversal restores the matching history entry", () => {
  const first = harness("/list");
  first.context.scrollY = 130;
  first.windowEvent("pagehide", {});
  const state = first.context.history.state;
  harness("/detail", {storage: first.storage, referrer: "https://app.test/list", historyLength: 2});
  const returned = harness("/list", {storage: first.storage, state, historyLength: 2, type: "back_forward"});
  returned.windowEvent("pageshow", {persisted: false});
  assert(returned.stack().index === 0 && returned.context.scrollY === 130, "traversal did not restore the older view");
});

Deno.test("external HTTP links use safe new tabs; internal and protocol links stay native", () => {
  const h = harness();
  const outside = anchor("https://elsewhere.test/docs");
  h.click(outside);
  assert(outside.target === "_blank" && outside.relations.has("noopener") && outside.relations.has("noreferrer"), "external link policy missing");
  for (const href of ["https://app.test/settings", "mailto:test@example.test", "tel:123"]) {
    const link = anchor(href);
    h.click(link);
    assert(!link.target, `unexpected target for ${href}`);
  }
  outside.href = "https://app.test/settings";
  h.click(outside);
  assert(!outside.target, "changing a link back to internal left an external target");
});

Deno.test("non-object history payloads are not converted into framework objects", () => {
  const h = harness();
  h.context.history.replaceState(["application", "array"], "", "/list");
  assert(Array.isArray(h.context.history.state), "array state was converted into an object");
  h.context.history.replaceState("application-string", "", "/list");
  assert(h.context.history.state === "application-string", "primitive state was overwritten");
});
