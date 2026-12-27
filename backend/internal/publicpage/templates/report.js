const LONG = 4500
const spoken = document.getElementById("spoken")

function prepare(root) {
  const form = root.querySelector("form")
  if (form) {
    form.noValidate = true
    requireForCopyright(form)
  }
  if (navigator.clipboard) for (const button of root.querySelectorAll("[data-copy]")) button.hidden = false
  for (const time of root.querySelectorAll("[data-wait]")) {
    const until = new Date(Date.now() + time.dataset.wait * 1000)
    time.textContent = "at " + until.toLocaleTimeString("en-GB", { timeStyle: "short" })
  }
}

function requireForCopyright(form) {
  const needed = form.elements.category.value === "copyright"
  for (const control of form.querySelectorAll("[data-for-copyright]")) control.required = needed
}

function check(control) {
  const wrong = !control.checkValidity()
  control.ariaInvalid = wrong ? "true" : null
  document.querySelector("#" + control.name + "-error span").textContent = wrong ? control.dataset.fix : ""
}

function sending(form, active) {
  form.querySelector("[type=submit]").ariaDisabled = active
  for (const control of form.elements) control.readOnly = active
  spoken.textContent = active ? "Sending report" : ""
}

function keepTyped(form, emptied) {
  for (const { name, value, checked } of form.elements) if (name) Object.assign(emptied.elements[name], { value, checked })
}

document.addEventListener("change", ({ target }) => {
  if (target.name === "category") requireForCopyright(target.form)
})

document.addEventListener("input", ({ target }) => {
  if (target.name !== "description") return
  const length = target.value.length
  document.getElementById("description-count").textContent = length < LONG ? "" : length + " of " + target.maxLength + " characters"
})

document.addEventListener("focusout", ({ target }) => {
  if (target.dataset?.fix && target.type !== "checkbox" && (target.value || target.ariaInvalid)) check(target)
})

document.addEventListener("click", async ({ target }) => {
  if (!target.dataset.copy) return
  await navigator.clipboard.writeText(target.dataset.copy)
  if (spoken.textContent) return
  const label = target.textContent
  target.style.minInlineSize = target.getBoundingClientRect().width + "px"
  target.textContent = spoken.textContent = "Copied"
  setTimeout(() => {
    target.textContent = label
    spoken.textContent = ""
  }, 1500)
})

document.addEventListener("submit", async (event) => {
  event.preventDefault()
  const form = event.target
  if (form.querySelector("[type=submit]").ariaDisabled === "true") return
  const unsent = document.getElementById("unsent")
  unsent.hidden = true
  sending(form, true)
  try {
    const response = await fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)) })
    const answer = new DOMParser().parseFromString(await response.text(), "text/html")
    const next = answer.getElementById("report")
    if (!next) throw new Error("unexpected answer")
    if (response.status === 413) keepTyped(form, next.querySelector("form"))
    document.title = answer.title
    document.getElementById("report").replaceWith(next)
    prepare(next)
    spoken.textContent = ""
    next.querySelector("[autofocus]").focus()
  } catch {
    sending(form, false)
    unsent.hidden = false
  }
})

prepare(document)
const link = new URLSearchParams(location.hash.slice(1)).get("url")
if (link) {
  document.getElementById("url").value = link
  document.getElementById("category").focus()
  history.replaceState(null, "", location.pathname)
}
