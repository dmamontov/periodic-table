import DOMPurify from 'dompurify';

/** Tags the app's generated markup uses now and in planned render sites. */
const ALLOWED_TAGS = ['sup', 'sub', 'br', 'b', 'i', 'em', 'strong', 'span'];

/** Class is the only attribute the generated markup carries. */
const ALLOWED_ATTR = ['class'];

/**
 * Strips disallowed tags, attributes and URL schemes from an HTML string.
 * Disallowed tags are unwrapped, their text content stays; script and style
 * bodies are removed whole (DOMPurify's FORBID_CONTENTS default).
 * KEEP_CONTENT stays at DOMPurify's default: the explicit false value would
 * also drop the text content of unwrapped tags.
 * Returns an empty string for empty or whitespace-only input.
 */
export function sanitizeHtml(html: string): string {
  if (!html.trim()) return '';
  return DOMPurify.sanitize(html, { ALLOWED_TAGS, ALLOWED_ATTR });
}
