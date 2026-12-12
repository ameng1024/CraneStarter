// Vitest runs in a real browser. Umi's package entry loads the Node-only CLI.
// A suite that exercises a runtime function must provide it through vi.mock.
function missingRuntime(): never {
  throw new Error('Provide a test implementation using vi.mock("@umijs/max")');
}

export {
  missingRuntime as history,
  missingRuntime as request,
  missingRuntime as Link,
  missingRuntime as FormattedMessage,
  missingRuntime as getAllLocales,
  missingRuntime as getIntl,
  missingRuntime as getLocale,
  missingRuntime as setLocale,
  missingRuntime as useIntl,
  missingRuntime as useAccess,
  missingRuntime as useModel,
  missingRuntime as useSearchParams,
};
