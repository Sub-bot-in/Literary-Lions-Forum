document.addEventListener("submit", async (event) => {
    const form = event.target.closest("form.reaction-form");
    if (!form) {
        return;
    }

    event.preventDefault();

    const controls = form.closest(".reaction-controls");
    const focusedLabel = event.submitter?.getAttribute("aria-label");
    if (!controls || !focusedLabel) {
        form.submit();
        return;
    }

    try {
        const response = await fetch(form.action, {
            method: "POST",
            body: new FormData(form),
            credentials: "same-origin",
            headers: { Accept: "text/html" },
        });
        if (!response.ok) {
            throw new Error("Reaction request failed");
        }

        const html = await response.text();
        const updatedPage = new DOMParser().parseFromString(html, "text/html");
        const updatedControls = updatedPage.getElementById(controls.id);
        if (!updatedControls) {
            throw new Error("Updated reaction controls were not found");
        }

        controls.replaceWith(updatedControls);
        const focusedButton = Array.from(
            updatedControls.querySelectorAll("button[aria-label]"),
        ).find((button) => button.getAttribute("aria-label") === focusedLabel);
        focusedButton?.focus({ preventScroll: true });
    } catch {
        form.submit();
    }
});
