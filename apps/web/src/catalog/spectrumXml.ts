import type { CollectionSpectrumData } from '../typings/collection/spectrum';

function field(parent: ParentNode, selector: string): string {
  return parent.querySelector(selector)?.textContent.trim() ?? '';
}

function numbers(parent: ParentNode, selector: string): number[] {
  return Array.from(parent.querySelectorAll(selector), (node) => {
    const value = node.textContent.trim();
    return value ? Number(value) : Number.NaN;
  });
}

export function parseSpectrumXml(xml: string, id: string): CollectionSpectrumData {
  if (xml.length > 8 * 1024 * 1024 || xml.includes('<!DOCTYPE')) throw new Error('Invalid spectrum XML');
  const doc = new DOMParser().parseFromString(xml, 'application/xml');
  const records = doc.querySelectorAll('ResultDataFile > ResultDataList > ResultData');
  if (doc.querySelector('parsererror') || records.length !== 1) throw new Error('Expected one RadiaCode result');
  const record = records.item(0);
  const spectra = record.querySelectorAll(':scope > EnergySpectrum');
  if (spectra.length !== 1) throw new Error('Expected one RadiaCode energy spectrum');
  const spectrum = spectra.item(0);

  const coefficients = numbers(spectrum, 'EnergyCalibration > Coefficients > Coefficient');
  if (coefficients.length !== 3 || !coefficients.every(Number.isFinite)) {
    throw new Error('Invalid energy calibration');
  }
  const calibration = coefficients as [number, number, number];

  const counts = numbers(spectrum, 'Spectrum > DataPoint');
  const channels = field(spectrum, 'NumberOfChannels');
  if (
    counts.length < 1 ||
    counts.length > 16384 ||
    (channels !== '' && Number(channels) !== counts.length) ||
    counts.some((count) => !Number.isInteger(count) || count < 0 || count > 0xffffffff)
  ) {
    throw new Error('Invalid spectrum channels');
  }
  const measurementTimeSec = Number(field(spectrum, 'MeasurementTime'));
  if (!Number.isFinite(measurementTimeSec) || measurementTimeSec <= 0) throw new Error('Invalid measurement time');

  return {
    id,
    device: field(record, 'DeviceConfigReference > Name') || 'RadiaCode-102',
    sample: field(spectrum, 'SpectrumName'),
    serialNumber: field(spectrum, 'SerialNumber'),
    measurementTimeSec,
    startTime: field(record, 'StartTime'),
    endTime: field(record, 'EndTime'),
    channels: counts.length,
    calibration,
    counts,
  };
}
