// Время и даты Календаря по Москве — независимо от часового пояса браузера.
// Моменты приходят с сервера в RFC 3339, даты дней — строками YYYY-MM-DD (уже по Москве).

const MOSCOW = "Europe/Moscow";

const timeFormat = new Intl.DateTimeFormat("ru-RU", {
  timeZone: MOSCOW,
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// Дата YYYY-MM-DD — это календарный день, а не момент: читаем её как полночь UTC и форматируем в UTC.
const dayLabelFormat = new Intl.DateTimeFormat("ru-RU", {
  timeZone: "UTC",
  weekday: "long",
  day: "numeric",
  month: "long",
});
const monthFormat = new Intl.DateTimeFormat("ru-RU", { timeZone: "UTC", month: "long" });

function dateAsUTC(date: string): Date {
  return new Date(`${date}T00:00:00Z`);
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** «10:00» по Москве для момента RFC 3339. */
export function formatTime(moment: string): string {
  return timeFormat.format(new Date(moment));
}

/** «10:00–11:00» по Москве. */
export function formatInterval(start: string, end: string): string {
  return `${formatTime(start)}–${formatTime(end)}`;
}

/** «Среда, 23 декабря». */
export function formatDayLabel(date: string): string {
  return capitalize(dayLabelFormat.format(dateAsUTC(date)));
}

/** «Декабрь». */
export function formatMonth(date: string): string {
  return capitalize(monthFormat.format(dateAsUTC(date)));
}

/** Число месяца: 23. */
export function dayOfMonth(date: string): number {
  return dateAsUTC(date).getUTCDate();
}

/** День недели с понедельника: 0 — Пн, 6 — Вс. */
export function weekdayFromMonday(date: string): number {
  return (dateAsUTC(date).getUTCDay() + 6) % 7;
}
