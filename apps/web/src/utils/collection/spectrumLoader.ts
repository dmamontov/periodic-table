import { catalog } from '../../catalog/current';
import { MediaKind } from '../../gen/catalog/v1/catalog_pb';
import type { CollectionSpectrumData } from '../../typings/collection/spectrum';
import { parseSpectrumXml } from '../../catalog/spectrumXml';

const prefix = `${MediaKind.GAMMA_SPECTRUM}:`;
const parsed = new Map<string, Promise<CollectionSpectrumData>>();

export async function getCollectionSpectrum(id: string | null | undefined): Promise<CollectionSpectrumData | null> {
  const url = getCollectionSpectrumXmlHref(id);
  if (!id || !url) return null;

  let pending = parsed.get(id);
  if (!pending) {
    pending = fetch(url)
      .then(async (response) => {
        if (!response.ok) throw new Error(`Spectrum download failed (${response.status})`);
        return parseSpectrumXml(await response.text(), id);
      })
      .catch((error: unknown) => {
        parsed.delete(id);
        throw error;
      });
    parsed.set(id, pending);
  }
  return pending;
}

export function getCollectionSpectrumXmlHref(id: string | null | undefined): string | null {
  if (!id) return null;
  return catalog.media[prefix + id] ?? null;
}
