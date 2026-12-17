// PrimeVue takes our tokens: Aura with an indigo primary (the accent) and a
// neutral grey surface, so no stock PrimeVue colour shows.
import { definePreset } from "@primeuix/themes"
import Aura from "@primeuix/themes/aura"

export const preset = definePreset(Aura, {
  semantic: {
    primary: {
      50: "#EEF2FF", 100: "#E0E7FF", 200: "#C7D2FE", 300: "#A5B4FC", 400: "#818CF8",
      500: "#6366F1", 600: "#4F46E5", 700: "#4338CA", 800: "#3730A3", 900: "#312E81", 950: "#1E1B4B",
    },
    colorScheme: {
      light: {
        surface: { 0: "#FFFFFF", 50: "#FAFAFB", 100: "#F3F4F6", 200: "#E5E7EB", 300: "#D1D5DB", 400: "#9CA3AF", 500: "#6B7280", 600: "#4B5563", 700: "#374151", 800: "#1F2937", 900: "#111827", 950: "#0B1020" },
      },
    },
    formField: { borderRadius: "8px" },
  },
})

export const primevueOptions = {
  theme: { preset, options: { darkModeSelector: false, cssLayer: false } },
}
