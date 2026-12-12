import { defineConfig } from 'orval';

const input = '../../../schema/level9/openapi.yaml';

export default defineConfig({
  places: {
    input,
    output: {
      target: 'src/api/generated/places.ts',
      client: 'react-query',
      httpClient: 'fetch',
      headers: true,
      baseUrl: { getBaseUrlFromSpecification: true },
      override: {
        // SSEは接続を開いたままEventSourceで購読し、Orvalは一覧・詳細の取得に使う。
        // 非2xxをrejectし、生成フックのisErrorでHTTPエラーを扱う。
        fetch: { forceSuccessResponse: true },
      },
    },
  },
  validation: {
    input,
    output: {
      target: 'src/api/generated/validation.ts',
      client: 'zod',
      override: { zod: { version: 4, generateReusableSchemas: true } },
    },
  },
});
