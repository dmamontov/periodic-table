import { afterEach, describe, expect, it, vi } from 'vitest';
import { getCollectionSpectrum, getCollectionSpectrumXmlHref } from '../../../src/utils/collection/spectrumLoader';

const KNOWN_ID = 'fixture';
const XML = `<ResultDataFile><ResultDataList><ResultData><EnergySpectrum>
  <EnergyCalibration><Coefficients><Coefficient>1</Coefficient><Coefficient>2</Coefficient>
  <Coefficient>0.001</Coefficient></Coefficients></EnergyCalibration>
  <MeasurementTime>60</MeasurementTime>
  <Spectrum><DataPoint>24</DataPoint><DataPoint>15</DataPoint></Spectrum>
</EnergySpectrum></ResultData></ResultDataList></ResultDataFile>`;

afterEach(() => vi.unstubAllGlobals());

describe('getCollectionSpectrum', () => {
  it('returns null for nullish or unknown ids', async () => {
    expect(await getCollectionSpectrum(null)).toBeNull();
    expect(await getCollectionSpectrum(undefined)).toBeNull();
    expect(await getCollectionSpectrum('not-a-real-id')).toBeNull();
  });

  it('clears a failed request and shares the retried XML parsing', async () => {
    const fetch = vi.fn<typeof globalThis.fetch>();
    fetch.mockResolvedValueOnce(new Response(null, { status: 503 })).mockResolvedValueOnce(new Response(XML));
    vi.stubGlobal('fetch', fetch);

    await expect(getCollectionSpectrum(KNOWN_ID)).rejects.toThrow('503');
    const results = await Promise.all([getCollectionSpectrum(KNOWN_ID), getCollectionSpectrum(KNOWN_ID)]);
    expect(results[0]).toMatchObject({ id: KNOWN_ID, counts: [24, 15], calibration: [1, 2, 0.001] });
    expect(results[0]).toBe(results[1]);
    expect(fetch).toHaveBeenCalledTimes(2);
    expect(fetch).toHaveBeenLastCalledWith('/media/test-spectrum');
  });
});

describe('XML manifest', () => {
  it('returns the same object for plotting and downloading', () => {
    expect(getCollectionSpectrumXmlHref(null)).toBeNull();
    expect(getCollectionSpectrumXmlHref('not-a-real-id')).toBeNull();
    expect(getCollectionSpectrumXmlHref(KNOWN_ID)).toBe('/media/test-spectrum');
  });
});
