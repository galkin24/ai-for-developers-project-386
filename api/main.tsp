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
}

@doc("Ответ проверки работоспособности")
model HealthResponse {
  @doc("Состояние сервиса")
  status: "ok";
}
