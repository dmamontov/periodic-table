import { describe, expect, it } from 'vitest';
import { parseSpectrumXml } from '../../src/catalog/spectrumXml';

const XML = `<ResultDataFile><ResultDataList><ResultData><EnergySpectrum>
  <SpectrumName><![CDATA[Measured sample & reference]]></SpectrumName>
  <NumberOfChannels>2</NumberOfChannels>
  <EnergyCalibration><Coefficients><Coefficient>1</Coefficient><Coefficient>2</Coefficient>
  <Coefficient>0.001</Coefficient></Coefficients></EnergyCalibration>
  <MeasurementTime>60</MeasurementTime>
  <Spectrum><DataPoint>24</DataPoint><DataPoint>15</DataPoint></Spectrum>
</EnergySpectrum></ResultData></ResultDataList></ResultDataFile>`;

describe('browser spectrum XML parser', () => {
  it('preserves the original display label and chart data', () => {
    expect(parseSpectrumXml(XML, 'sample')).toMatchObject({
      id: 'sample',
      sample: 'Measured sample & reference',
      counts: [24, 15],
      channels: 2,
      calibration: [1, 2, 0.001],
      measurementTimeSec: 60,
    });
  });

  it('fills optional fields from the original document', () => {
    const xml = XML.replace(
      '<ResultData>',
      '<ResultData><DeviceConfigReference><Name>RadiaCode-103</Name></DeviceConfigReference>',
    ).replace('<NumberOfChannels>2</NumberOfChannels>', '<SerialNumber>serial</SerialNumber>');
    expect(parseSpectrumXml(xml, 'sample')).toMatchObject({
      device: 'RadiaCode-103',
      serialNumber: 'serial',
      channels: 2,
    });
  });

  it.each([
    '<not-closed>',
    '<some-other-document/>',
    '<ResultDataFile><ResultDataList><ResultData/></ResultDataList></ResultDataFile>',
    ' '.repeat(8 * 1024 * 1024 + 1),
    '<!DOCTYPE ResultDataFile>' + XML,
    XML.replace('24', '-1'),
    XML.replace('24', '1.2'),
    XML.replace('24', '4294967296'),
    XML.replace('24', ' '),
    XML.replace(/<DataPoint>\d+<\/DataPoint>/g, ''),
    XML.replace('NumberOfChannels>2', 'NumberOfChannels>16385').replace(
      '<DataPoint>24</DataPoint><DataPoint>15</DataPoint>',
      '<DataPoint>0</DataPoint>'.repeat(16385),
    ),
    XML.replace('NumberOfChannels>2', 'NumberOfChannels>3'),
    XML.replace('0.001', 'Infinity'),
    XML.replace('<Coefficient>0.001</Coefficient>', ''),
    XML.replace('MeasurementTime>60', 'MeasurementTime>NaN'),
    XML.replace('MeasurementTime>60', 'MeasurementTime>0'),
  ])('rejects invalid XML and invalid measurement fields', (input) => {
    expect(() => parseSpectrumXml(input, 'sample')).toThrow();
  });
});
