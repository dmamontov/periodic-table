import { copyFile, readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

const directory = process.argv[2];
if (!directory) throw new Error('Pass the path of an exported public seed');
const draftFile = join(directory, 'catalog.json');
const draft = JSON.parse(await readFile(draftFile, 'utf8'));
if (Object.keys(draft.collection).length || Object.keys(draft.wishlist).length) {
  throw new Error('The smoke test expects a public seed without owner data');
}

const id = 'browser-test-spectrum';
const data = Array.from({ length: 64 }, (_, index) => `<DataPoint>${1 + (index % 11)}</DataPoint>`).join('');
await writeFile(join(directory, 'media', 'collection-spectra', `${id}.xml`),
  `<?xml version="1.0" encoding="UTF-8"?>
<ResultDataFile><ResultDataList><ResultData><EnergySpectrum>
  <SpectrumName>Browser test fixture</SpectrumName>
  <NumberOfChannels>64</NumberOfChannels>
  <EnergyCalibration><Coefficients>
    <Coefficient>0</Coefficient><Coefficient>3</Coefficient><Coefficient>0</Coefficient>
  </Coefficients></EnergyCalibration>
  <MeasurementTime>60</MeasurementTime>
  <Spectrum>${data}</Spectrum>
</EnergySpectrum></ResultData></ResultDataList></ResultDataFile>`);
await copyFile(join(directory, 'media', 'collection-spectra', `${id}.xml`),
  join(directory, 'media', 'collection-spectra', `${id}-extra.xml`));
draft.collection.U = {
  spectrum: { id, filename: `${id}.xml` },
  physical: { acquiredDate: '2000-01-02' },
  history: [{ physical: { acquiredDate: '2000-01-01', description: null }, retained: false }],
  alternates: [{ physical: { weight: { mg: 123, approx: true } } }],
};
draft.wishlist.H = [];
draft.wishlist.Fe = [{ isotope: '', status: 'ordered' }];
await writeFile(draftFile, JSON.stringify(draft, null, 2) + '\n');
