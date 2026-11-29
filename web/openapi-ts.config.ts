import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "../api/generated/openapi.yaml",
  output: "src/api/generated",
});
