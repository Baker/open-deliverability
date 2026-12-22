package middleware

import (
	"bytes"

	"go.laravel.com/web"
)

// Scalar copies Markdown through clipboard.write, which Brave rejects, and
// then shows "Failed to copy Markdown". Copy during the click instead, and
// keep that handler from running.
const docsCopyScript = `<script>
(() => {
  let spec = null;
  fetch("/api/docs/openapi.json").then((response) => response.json()).then((document) => { spec = document; }).catch(() => {});

  document.addEventListener("click", (event) => {
    const button = event.target && event.target.closest && event.target.closest("button");
    if (!button || !label(button).includes("Copy as Markdown")) return;
    const markdown = markdownFor(button);
    if (markdown == null) return;
    event.preventDefault();
    event.stopPropagation();
    event.stopImmediatePropagation();
    const copied = copyText(markdown);
    const writing = navigator.clipboard && navigator.clipboard.writeText && navigator.clipboard.writeText(markdown);
    if (writing && writing.then) writing.then(() => show(button, "Copied")).catch(() => { if (!copied) show(button, "Copy failed"); });
    else show(button, copied ? "Copied" : "Copy failed");
  }, true);

  function label(button) {
    return (button.getAttribute("aria-label") || "") + " " + (button.textContent || "");
  }

  function markdownFor(button) {
    const section = button.closest("section");
    const match = section && section.id.match(/(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|TRACE)(\/.*)$/);
    if (match && spec) {
      const rendered = render(spec, match[1], match[2]);
      if (rendered) return rendered;
    }
    return section ? section.innerText : null;
  }

  function render(document, method, path) {
    const operation = document.paths && document.paths[path] && document.paths[path][method.toLowerCase()];
    if (!operation) return null;
    const lines = ["# " + method + " " + path, ""];
    if (operation.operationId) lines.push("- Operation ID: " + operation.operationId, "");
    if (operation.summary) lines.push(operation.summary, "");
    if (operation.description) lines.push(operation.description, "");
    const content = operation.requestBody && operation.requestBody.content;
    if (content) {
      lines.push("## Request body", "");
      Object.keys(content).forEach((type) => {
        lines.push("Content type: " + type, "", JSON.stringify(deref(document, content[type].schema, new Set()), null, 2), "");
      });
    }
    lines.push("## Responses", "");
    Object.keys(operation.responses || {}).forEach((status) => {
      const response = operation.responses[status] || {};
      lines.push("### " + status, "", response.description || "", "");
    });
    return lines.join("\n");
  }

  function deref(document, schema, seen) {
    if (!schema || typeof schema !== "object") return schema;
    if (schema.$ref) {
      const name = schema.$ref.split("/").pop();
      if (seen.has(name)) return { $ref: name };
      seen.add(name);
      const resolved = deref(document, document.components && document.components.schemas && document.components.schemas[name], seen);
      seen.delete(name);
      return resolved;
    }
    if (Array.isArray(schema)) return schema.map((item) => deref(document, item, seen));
    const out = {};
    Object.keys(schema).forEach((key) => {
      out[key] = schema[key] && typeof schema[key] === "object" ? deref(document, schema[key], seen) : schema[key];
    });
    return out;
  }

  function copyText(value) {
    const area = document.createElement("textarea");
    area.value = value;
    area.style.position = "fixed";
    area.style.top = "0";
    area.style.left = "0";
    area.style.width = "2em";
    area.style.height = "2em";
    area.style.padding = "0";
    area.style.border = "none";
    area.style.outline = "none";
    area.style.boxShadow = "none";
    area.style.background = "transparent";
    document.body.append(area);
    area.focus();
    area.select();
    area.setSelectionRange(0, area.value.length);
    let ok = false;
    try { ok = document.execCommand("copy"); } catch { ok = false; }
    area.remove();
    return ok;
  }

  function show(button, text) {
    const span = Array.from(button.querySelectorAll("span")).find((el) => /Copy|Copied|failed/i.test(el.textContent || ""));
    const node = span || button;
    const previous = node.textContent;
    node.textContent = text;
    setTimeout(() => { if (node.textContent === text) node.textContent = previous; }, 1500);
  }
})();
</script>
`

var scalarScript = []byte(`<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference`)

// DocsCopy lets the API docs copy Markdown in Brave.
type DocsCopy struct{}

func (DocsCopy) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if r.URL.Path != "/api/docs" || res == nil || !bytes.Contains(res.Body, scalarScript) {
		return res
	}
	res.Body = bytes.Replace(res.Body, scalarScript, append([]byte(docsCopyScript), scalarScript...), 1)
	if res.Header == nil {
		res.Header = make(map[string][]string)
	}
	res.Header.Set("Cache-Control", "no-store")
	return res
}
