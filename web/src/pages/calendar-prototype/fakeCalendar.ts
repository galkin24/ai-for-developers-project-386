// PROTOTYPE, выбросить: фейковый Календарь по правилам из «Правил времени» и «API бронирования».
// Europe/Moscow (UTC+3), Пн–Пт 09:00–18:00, шаг 30 минут, окно 14 дней с сегодня, прошедшие старты не приходят.
import { ref } from "vue";

const MSK_OFFSET_MS = 3 * 60 * 60 * 1000;
const WORK_START = 9 * 60;
const WORK_END = 18 * 60;
const STEP = 30;

export type FakeSlot = {
  key: string;
  startMinutes: number;
  endMinutes: number;
  available: boolean;
};

export type FakeDay = {
  date: string;
  weekday: number;
  dayOfMonth: number;
  month: number;
  slots: FakeSlot[];
};

export type GuestInput = { name: string; email: string; comment: string };

export type Booked = { day: FakeDay; slot: FakeSlot; guest: GuestInput };

const WEEKDAYS = ["Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"];
const WEEKDAYS_LONG = [
  "воскресенье",
  "понедельник",
  "вторник",
  "среда",
  "четверг",
  "пятница",
  "суббота",
];
const MONTHS = [
  "января",
  "февраля",
  "марта",
  "апреля",
  "мая",
  "июня",
  "июля",
  "августа",
  "сентября",
  "октября",
  "ноября",
  "декабря",
];
const MONTHS_NOMINATIVE = [
  "Январь",
  "Февраль",
  "Март",
  "Апрель",
  "Май",
  "Июнь",
  "Июль",
  "Август",
  "Сентябрь",
  "Октябрь",
  "Ноябрь",
  "Декабрь",
];

export const weekdayShort = (d: FakeDay) => WEEKDAYS[d.weekday];
export const weekdayLong = (d: FakeDay) => WEEKDAYS_LONG[d.weekday];
export const monthGenitive = (d: FakeDay) => MONTHS[d.month];
export const monthNominative = (m: number) => MONTHS_NOMINATIVE[m];
export const hhmm = (minutes: number) =>
  `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;
export const dayLabel = (d: FakeDay) => `${weekdayLong(d)}, ${d.dayOfMonth} ${monthGenitive(d)}`;

function pseudoBusy(seed: string): boolean {
  let h = 0;
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return h % 4 === 0;
}

function buildDays(durationMinutes: number): FakeDay[] {
  const now = Date.now();
  const mskToday = new Date(now + MSK_OFFSET_MS);
  const days: FakeDay[] = [];
  for (let i = 0; i < 14; i++) {
    const d = new Date(
      Date.UTC(mskToday.getUTCFullYear(), mskToday.getUTCMonth(), mskToday.getUTCDate() + i),
    );
    const date = d.toISOString().slice(0, 10);
    const weekday = d.getUTCDay();
    const slots: FakeSlot[] = [];
    if (weekday >= 1 && weekday <= 5) {
      for (let m = WORK_START; m + durationMinutes <= WORK_END; m += STEP) {
        const startInstant = d.getTime() + m * 60_000 - MSK_OFFSET_MS;
        if (startInstant <= now) continue;
        slots.push({
          key: `${date}T${hhmm(m)}`,
          startMinutes: m,
          endMinutes: m + durationMinutes,
          available: !pseudoBusy(`${date}${m}`),
        });
      }
    }
    days.push({ date, weekday, dayOfMonth: d.getUTCDate(), month: d.getUTCMonth(), slots });
  }
  return days;
}

/** Состояние фейкового Календаря: book() с simulateConflict отвечает «как 409 slot_taken». */
export function useFakeCalendar(durationMinutes: number) {
  const days = ref<FakeDay[]>(buildDays(durationMinutes));
  const booked = ref<Booked | null>(null);

  function book(
    day: FakeDay,
    slot: FakeSlot,
    guest: GuestInput,
    simulateConflict: boolean,
  ): "ok" | "slot_taken" {
    const target = days.value
      .find((d) => d.date === day.date)
      ?.slots.find((s) => s.key === slot.key);
    if (!target) return "slot_taken";
    // Помечаем занятым: при конфликте его «заняли» другие, при успехе — мы.
    for (const s of days.value.find((d) => d.date === day.date)!.slots) {
      if (s.startMinutes < slot.endMinutes && slot.startMinutes < s.endMinutes) s.available = false;
    }
    if (simulateConflict) return "slot_taken";
    booked.value = { day, slot, guest };
    return "ok";
  }

  function reset() {
    days.value = buildDays(durationMinutes);
    booked.value = null;
  }

  return { days, booked, book, reset };
}
