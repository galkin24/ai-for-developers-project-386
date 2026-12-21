import { APP_NOW } from "./env.ts";

const DAY_MS = 24 * 60 * 60 * 1000;
const MSK_OFFSET_MS = 3 * 60 * 60 * 1000;

/**
 * День по Москве в формате YYYY-MM-DD, отстоящий на `offset` дней от APP_NOW.
 *
 * Эндпоинта сброса нет: сервер один на весь прогон, Записи копятся.
 * Поэтому сценарий, который создаёт Записи, работает в своём дне,
 * а сценарий, который создаёт или меняет Типы встреч, — со своим Типом встречи.
 *
 * Занятые дни (offset → сценарий), дополняйте при добавлении сценария:
 *   0 — сегодня, никем не занят
 */
export function scenarioDay(offset: number): string {
  return new Date(Date.parse(APP_NOW) + MSK_OFFSET_MS + offset * DAY_MS).toISOString().slice(0, 10);
}
