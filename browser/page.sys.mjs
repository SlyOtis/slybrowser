export async function pageScript({ name, selectors, selector, version = "", wait = 0, url = "", pattern = "" }) {
  const pause = ms => new Promise(resolve => setTimeout(resolve, ms));
  const found = async query => {
    const until = Date.now() + wait;
    while (!document.querySelector(query) && Date.now() < until) {
      await pause(250);
    }
    return [...document.querySelectorAll(query)];
  };
  const read = (row, field) => {
    const at = field.lastIndexOf("@");
    const query = (at < 0 ? field : field.slice(0, at)).trim();
    const attribute = at < 0 ? "" : field.slice(at + 1).trim();
    const node = query ? row.querySelector(query) : row;
    if (!node) {
      return "";
    }
    if (!attribute) {
      return (node.textContent ?? "").replace(/\s+/g, " ").trim();
    }
    if (attribute === "href" || attribute === "src") {
      return node[attribute] ?? "";
    }
    return node.getAttribute(attribute) ?? "";
  };
  const label = () => {
    const named = version ? read(document.documentElement, version) : "";
    if (named) {
      return named;
    }
    const assets = [...document.querySelectorAll("script[src], link[rel=\"stylesheet\"][href]")].map(node => node.src || node.href).sort().join(" ");
    let hash = 2166136261;
    for (let at = 0; at < assets.length; at++) {
      hash = Math.imul(hash ^ assets.charCodeAt(at), 16777619) >>> 0;
    }
    return assets ? `assets:${hash.toString(16)}` : "";
  };
  if (name === "fetch") {
    const response = await fetch(url, { credentials: "include", cache: "no-store" });
    const fetched = new DOMParser().parseFromString(await response.text(), "text/html");
    const { row, ...fields } = selectors ?? {};
    const rows = row ? [...fetched.querySelectorAll(row)].filter(node => !pattern || new RegExp(pattern).test(node.textContent ?? "")).map(node => Object.fromEntries(Object.entries(fields).map(([key, field]) => [key, read(node, String(field))]))) : [];
    const root = fetched.documentElement;
    root.querySelectorAll("svg").forEach(node => node.replaceChildren());
    root.querySelectorAll("style, noscript, link, template, iframe, img, picture, video, canvas, script:not([type=\"application/json\"])").forEach(node => node.remove());
    const head = [...fetched.querySelectorAll("meta[name], meta[property]")].map(node => node.outerHTML).join("");
    return { url: response.url, status: response.status, title: fetched.title, rows, html: (head + (fetched.body ?? root).outerHTML).replace(/<!--[\s\S]*?-->/g, "").replace(/\s+/g, " ").slice(0, 120000) };
  }
  if (name === "html") {
    await pause(wait);
    const root = document.documentElement.cloneNode(true);
    root.querySelectorAll("svg").forEach(node => node.replaceChildren());
    root.querySelectorAll("script, style, noscript, link, template, iframe, img, picture, video, canvas").forEach(node => node.remove());
    for (const node of root.querySelectorAll("*")) {
      for (const attribute of [...node.attributes]) {
        if (attribute.name === "style" || attribute.value.length > 160) {
          node.removeAttribute(attribute.name);
        }
      }
    }
    const body = root.querySelector("body") ?? root;
    const head = [...document.querySelectorAll("meta[name], meta[property]")].map(node => node.outerHTML).join("");
    return { url: location.href, title: document.title, html: (head + body.outerHTML).replace(/<!--[\s\S]*?-->/g, "").replace(/\s+/g, " ").slice(0, 160000) };
  }
  if (name === "query") {
    const { row, ...fields } = selectors ?? {};
    if (!row) {
      throw new Error("query needs the selector row");
    }
    const rows = await found(row);
    return { url: location.href, version: label(), rows: rows.map(node => Object.fromEntries(Object.entries(fields).map(([key, field]) => [key, read(node, String(field))]))) };
  }
  if (name === "signature") {
    const links = [...new Set([...document.querySelectorAll("a[href]")].map(node => node.href))].sort().join(" ");
    const feed = document.querySelector("link[rel=\"alternate\"][type*=\"rss\"], link[rel=\"alternate\"][type*=\"atom\"]")?.href ?? "";
    let fed = "";
    if (feed) {
      try {
        fed = await (await fetch(feed, { cache: "no-store" })).text();
      } catch {
        fed = "";
      }
    }
    const text = `${document.title} ${links} ${fed}`;
    let hash = 2166136261;
    for (let at = 0; at < text.length; at++) {
      hash = Math.imul(hash ^ text.charCodeAt(at), 16777619) >>> 0;
    }
    return { url: location.href, feed, signature: hash.toString(16) };
  }
  if (name === "click") {
    const [node] = await found(selector);
    if (!node) {
      throw new Error(`nothing on the page matches ${selector}`);
    }
    node.click();
    return { url: location.href, clicked: selector };
  }
  throw new Error(`no page message named ${name}`);
}
