import tseslint from "typescript-eslint";

export default [
  { ignores: ["dist/**", "node_modules/**", "test-results/**"] },
  ...tseslint.configs.recommended,
];
