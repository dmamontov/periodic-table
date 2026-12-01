import type { App } from 'vue';
import VueDOMPurifyHTML from 'vue-dompurify-html';

/** Tags the app's generated markup uses now and in planned render sites. */
const ALLOWED_TAGS = ['sup', 'sub', 'br', 'b', 'i', 'em', 'strong', 'span'];

/** Class is the only attribute the generated markup carries. */
const ALLOWED_ATTR = ['class'];

/**
 * Installs the v-dompurify-html directive for every v-html-style binding.
 * Sanitization happens once, at the render boundary, so no HTML-producing
 * call site can forget it: any string reaching v-dompurify-html is stripped
 * to the allowlist regardless of where it was built.
 */
export function installSanitizeHtml(app: App): void {
  app.use(VueDOMPurifyHTML, {
    default: { ALLOWED_TAGS, ALLOWED_ATTR },
  });
}
