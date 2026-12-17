import { createRouter, createWebHistory } from "vue-router"

import { useSession } from "@/stores/session"

// Screens are lazy-loaded so the first paint stays small.
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/login", name: "login", component: () => import("@/pages/LoginPage.vue"), meta: { public: true } },
    { path: "/closed", name: "closed", component: () => import("@/pages/ClosedPage.vue"), meta: { public: true } },
    { path: "/expired", name: "expired", component: () => import("@/pages/ExpiredPage.vue"), meta: { public: true } },
    { path: "/change-password", name: "change-password", component: () => import("@/pages/ChangePasswordPage.vue") },
    { path: "/", name: "dashboard", component: () => import("@/pages/HomePage.vue") },
    { path: "/settings", name: "settings", component: () => import("@/pages/SettingsPage.vue") },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
})

router.beforeEach(async (to) => {
  const session = useSession()
  if (!session.loaded) await session.load()
  if (session.closed && to.name !== "closed") return { name: "closed" }
  if (!session.closed && to.name === "closed") return { name: "login" }
  if (session.expired && !session.me && !to.meta.public) return { name: "expired" }
  if (!session.me && !to.meta.public) return { name: "login" }
  if (session.me && to.name === "login") return { path: "/" }
  if (session.me?.must_change_password && to.name !== "change-password") return { name: "change-password" }
  if (session.me && !session.me.must_change_password && to.name === "change-password") return { path: "/" }
})
