const localTimeFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: "long",
    timeStyle: "short",
    hourCycle: "h23",
});

document.querySelectorAll("time[datetime]").forEach((el) => {
    const date = new Date(el.getAttribute("datetime"));
    if (!Number.isNaN(date.getTime())) {
        el.textContent = localTimeFormat.format(date);
    }
});
