import { writeFile } from 'node:fs/promises';

const target = process.argv[2];
if (!target) throw new Error('Pass the output path for the synthetic spectrum XML');

const data = Array.from({ length: 64 }, (_, index) => `<DataPoint>${1 + (index % 11)}</DataPoint>`).join('');
await writeFile(target,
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
