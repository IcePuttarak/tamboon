import { summaryDonations } from '../helpers';

describe('helpers', () => {
  it('summaryDonations should return total donations', () => {
    expect(summaryDonations([1, 2, 3, 4])).toEqual(10);
  });
});
