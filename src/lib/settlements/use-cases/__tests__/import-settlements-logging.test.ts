import { beforeEach, describe, expect, it } from 'vitest';

import { expectNoPersonalData } from '@/__tests__/helpers/expect-no-personal-data';
import {
  mocks,
  resetImportMocks,
  upload,
} from '@/__tests__/helpers/settlement-import/import-mocks';
import { importSettlements } from '@/lib/settlements/use-cases/import-settlements';

const CLEAN = { cleanImport: true, skipValidation: false };
const FILE_NAME = 'owner-name.pdf';

const logged = (mock: typeof mocks.logInfo) => mock.mock.calls;
const messages = (mock: typeof mocks.logInfo) =>
  logged(mock).map(([, message]) => message);

describe('settlement import logs', () => {
  beforeEach(() => {
    resetImportMocks();
  });

  it('logs the start with the file count and options', async () => {
    await importSettlements([upload(FILE_NAME)], []);

    expect(mocks.logInfo).toHaveBeenCalledWith(
      { fileCount: 1, cleanImport: false, skipValidation: false },
      'Settlement import started'
    );
  });

  it('logs each saved file with its document type and counts', async () => {
    await importSettlements([upload(FILE_NAME)], []);

    expect(mocks.logInfo).toHaveBeenCalledWith(
      {
        documentType: 'utility',
        recordCount: 1,
        created: 1,
        updated: 0,
        unchanged: 0,
      },
      'Settlement file saved'
    );
    expect(mocks.logWarn).not.toHaveBeenCalled();
  });

  it('warns about a rejected file with error kinds only', async () => {
    mocks.candidates.mockResolvedValue([]);

    await importSettlements([upload(FILE_NAME)], []);

    expect(mocks.logWarn).toHaveBeenCalledWith(
      {
        documentType: 'utility',
        errors: { match: 1 },
        warningCount: 0,
      },
      'Settlement file not saved'
    );
    expect(messages(mocks.logInfo)).not.toContain('Settlement file saved');
  });

  it('never logs a file name', async () => {
    mocks.candidates.mockResolvedValueOnce([]);
    await importSettlements([upload(FILE_NAME)], []);
    await importSettlements([upload(FILE_NAME)], [], CLEAN);

    expectNoPersonalData([mocks.logInfo, mocks.logWarn], [FILE_NAME]);
  });

  it('logs the clean import outcome with the removed counts', async () => {
    await importSettlements([upload(FILE_NAME)], [], CLEAN);

    expect(mocks.logInfo).toHaveBeenCalledWith(
      {
        fileCount: 1,
        recordCount: 1,
        removedUtility: 1,
        removedAnnual: 0,
      },
      'Clean settlement import completed'
    );
  });

  it('warns when a clean import is aborted by a rejected file', async () => {
    mocks.candidates.mockResolvedValue([]);

    await importSettlements([upload(FILE_NAME)], [], CLEAN);

    expect(mocks.logWarn).toHaveBeenCalledWith(
      { fileCount: 1, rejectedCount: 1 },
      'Clean settlement import aborted, nothing removed or saved'
    );
    expect(messages(mocks.logInfo)).not.toContain(
      'Clean settlement import completed'
    );
  });
});
