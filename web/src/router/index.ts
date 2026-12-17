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
    { path: "/hosts", name: "hosts", component: () => import("@/pages/HostsPage.vue") },
    { path: "/hosts/new", name: "host-new", component: () => import("@/pages/AddHostPage.vue") },
    { path: "/hosts/:name", name: "host", component: () => import("@/pages/HostDetailPage.vue") },
    { path: "/certificates", name: "certificates", component: () => import("@/pages/CertificatesPage.vue") },
    { path: "/access-lists", component: () => import("@/pages/ListsPage.vue"), meta: { list: "access-lists" } },
    { path: "/ip-lists", component: () => import("@/pages/ListsPage.vue"), meta: { list: "ip-lists" } },
    { path: "/country-lists", component: () => import("@/pages/ListsPage.vue"), meta: { list: "country-lists" } },
    { path: "/rate-limits", component: () => import("@/pages/ListsPage.vue"), meta: { list: "rate-limits" } },
    { path: "/upstreams", component: () => import("@/pages/ListsPage.vue"), meta: { list: "upstreams" } },
    { path: "/streams", component: () => import("@/pages/ListsPage.vue"), meta: { list: "streams" } },
    { path: "/error-pages", component: () => import("@/pages/ListsPage.vue"), meta: { list: "error-pages" } },
    { path: "/real-ip", component: () => import("@/pages/StatusPage.vue"), meta: { status: "real-ip" } },
    { path: "/nginx", component: () => import("@/pages/StatusPage.vue"), meta: { status: "nginx" } },
    { path: "/monitoring", component: () => import("@/pages/StatusPage.vue"), meta: { status: "monitoring" } },
    { path: "/logs", name: "logs", component: () => import("@/pages/LogsPage.vue") },
    { path: "/check", name: "check", component: () => import("@/pages/ConfigCheckPage.vue") },
    { path: "/history", name: "history", component: () => import("@/pages/HistoryPage.vue") },
    { path: "/export-import", name: "export-import", component: () => import("@/pages/ExportImportPage.vue") },
    { path: "/updates", name: "updates", component: () => import("@/pages/UpdatesPage.vue") },
    { path: "/lab", name: "lab", component: () => import("@/pages/LabPage.vue") },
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
