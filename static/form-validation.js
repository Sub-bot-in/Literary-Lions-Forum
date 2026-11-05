document.querySelectorAll("textarea[required], input[type=text][required]").forEach((field) => {
    field.addEventListener("input", () => {
        const onlySpaces = field.value !== "" && field.value.trim() === "";
        field.setCustomValidity(onlySpaces ? "Please enter text, not only spaces." : "");
    });
});
