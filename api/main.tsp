import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Calendar API" })
@info(#{ version: "0.1.0" })
@doc("Сервис записи на звонок: типы встреч, свободные слоты и бронирования.")
@server("http://localhost:8080", "Локальный сервер")
namespace Calendar;

@route("/api")
namespace Api {
  @summary("Проверка работоспособности")
  @get
  @route("/health")
  op getHealth(): HealthResponse;

  @summary("Каталог типов встреч")
  @doc("Все типы встреч Владельца: по длительности по возрастанию, при равной длительности — по названию.")
  @get
  @route("/meeting-types")
  op listMeetingTypes(): MeetingTypeList;
}

@doc("Ответ проверки работоспособности")
model HealthResponse {
  @doc("Состояние сервиса")
  status: "ok";
}

@doc("Тип встречи, которую предлагает Владелец")
model MeetingType {
  @doc("Внутренний идентификатор")
  @format("uuid")
  id: string;

  @doc("Слаг для публичной ссылки /book/{slug}: a-z, 0-9 и одиночные дефисы, уникален среди типов встреч")
  @minLength(3)
  @maxLength(64)
  @pattern("^[a-z0-9]+(-[a-z0-9]+)*$")
  slug: string;

  @doc("Название")
  name: string;

  @doc("Описание")
  description: string;

  @doc("Длительность в минутах")
  @minValue(1)
  durationMinutes: int32;
}

@doc("Каталог типов встреч")
model MeetingTypeList {
  @doc("Типы встреч по длительности по возрастанию, при равной длительности — по названию")
  meetingTypes: MeetingType[];
}
