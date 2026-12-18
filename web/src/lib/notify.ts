// The one place that shows a toast. Pages call notify.ok("Host enabled.") and never import
// vue-sonner themselves, so changing the toast library is a one-file change.
import { toast } from "vue-sonner"

export const notify = {
  ok: (message: string) => toast.success(message),
  info: (message: string) => toast.info(message),
  /** A failure stays until closed: the reader needs time to read nginx's words. */
  bad: (message: string, detail?: string) => toast.error(message, { description: detail, duration: 10000 }),
}
