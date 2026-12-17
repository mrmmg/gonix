import js from "@eslint/js"
import pluginVue from "eslint-plugin-vue"
import tseslint from "typescript-eslint"

export default [
  { ignores: ["dist/**", "node_modules/**"] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs["flat/recommended"],
  {
    files: ["**/*.vue"],
    languageOptions: { parserOptions: { parser: tseslint.parser } },
  },
  {
    // Browser APIs the app uses that ESLint's core globals do not list.
    languageOptions: { globals: { EventSource: "readonly", File: "readonly", Event: "readonly", HTMLInputElement: "readonly" } },
    rules: {
      "vue/multi-word-component-names": "off",
      "vue/max-attributes-per-line": "off",
      "vue/singleline-html-element-content-newline": "off",
      "vue/html-self-closing": "off",
      "vue/html-indent": "off",
      "vue/html-closing-bracket-newline": "off",
      "vue/first-attribute-linebreak": "off",
      "vue/attributes-order": "off",
      // One source of truth for icons: nothing outside lib/icons.ts may import ~icons/...
      "no-restricted-imports": ["error", { patterns: [{ group: ["~icons/*"], message: "Import icons from @/lib/icons, the one shared file." }] }],
      // PrimeVue is wrapped by our own components; screens never import it.
      "no-restricted-syntax": "off",
    },
  },
  {
    files: ["src/lib/icons.ts"],
    rules: { "no-restricted-imports": "off" },
  },
  {
    // Only the wrapper components may import PrimeVue.
    files: ["src/pages/**", "src/layouts/**", "src/stores/**", "src/api/**", "src/router/**"],
    rules: { "no-restricted-imports": ["error", { patterns: [{ group: ["~icons/*"], message: "Import icons from @/lib/icons." }, { group: ["primevue/*", "primevue"], message: "Use our own components in src/components; they wrap PrimeVue." }] }] },
  },
]
