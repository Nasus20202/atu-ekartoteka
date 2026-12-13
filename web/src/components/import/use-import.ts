import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';

import { confirmSteps } from '@/components/import/confirm-steps';
import {
  CLEAN_IMPORT_CONFIRMATION,
  CLEAN_IMPORT_FINAL_CONFIRMATION,
  CLEAN_IMPORT_WARNING,
  SKIP_VALIDATION_CONFIRMATION,
  SKIP_VALIDATION_FINAL_CONFIRMATION,
} from '@/components/import/import-confirmations';
import {
  type PreparedImportFile,
  prepareImportFiles,
} from '@/components/import/prepare-import-files';
import type { ImportResponse } from '@/components/import/types';
import { useConfirm } from '@/components/providers/confirm-dialog';
import { getErrorMessage } from '@/lib/shared/utils/error-message';
import { jsonPoster } from '@/platform/api/json-mutation';

const IMPORT_URL = '/api/admin/import';
const IMPORT_FAILED_MESSAGE = 'Import nie powiódł się';

interface ImportBody {
  files: PreparedImportFile[];
  cleanImport: boolean;
  skipValidation: boolean;
  confirmedChargeRemovals?: Record<string, number>;
}

const runImport = jsonPoster<ImportBody, ImportResponse>(
  IMPORT_URL,
  IMPORT_FAILED_MESSAGE
);

/** State and handlers driving the data import form. */
export function useImport(fetchStats: () => Promise<void>) {
  const confirm = useConfirm();
  const { mutateAsync: startImport } = useMutation({
    mutationFn: runImport,
  });
  const [files, setFiles] = useState<FileList | null>(null);
  const [loading, setLoading] = useState(false);
  const [response, setResponse] = useState<ImportResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [cleanImport, setCleanImport] = useState(false);
  const [skipValidation, setSkipValidation] = useState(false);

  function handleFileChange(event: React.ChangeEvent<HTMLInputElement>) {
    if (event.target.files && event.target.files.length > 0) {
      setFiles(event.target.files);
      setResponse(null);
      setError(null);
    }
  }

  async function runImportWith(
    confirmedChargeRemovals?: Record<string, number>
  ) {
    if (!files) {
      return;
    }

    if (cleanImport && !confirmedChargeRemovals) {
      const confirmed = await confirm(CLEAN_IMPORT_CONFIRMATION);

      if (!confirmed) {
        return;
      }
    }

    setLoading(true);
    setError(null);
    setResponse(null);

    try {
      const fileData = await prepareImportFiles(files);

      const data = await startImport({
        files: fileData,
        cleanImport,
        skipValidation,
        ...(confirmedChargeRemovals && { confirmedChargeRemovals }),
      });

      setResponse(data);
      if (data.success) {
        await fetchStats();
      }
    } catch (err) {
      setError(getErrorMessage(err, IMPORT_FAILED_MESSAGE));
    } finally {
      setLoading(false);
    }
  }

  const handleImport = () => runImportWith();

  const handleConfirmChargeRemovals = (confirmations: Record<string, number>) =>
    runImportWith(confirmations);

  async function handleSkipValidationChange(checked: boolean) {
    if (
      checked &&
      !(await confirmSteps(confirm, [
        SKIP_VALIDATION_CONFIRMATION,
        SKIP_VALIDATION_FINAL_CONFIRMATION,
      ]))
    ) {
      return;
    }

    setSkipValidation(checked);
  }

  async function handleCleanImportChange(checked: boolean) {
    if (
      checked &&
      !(await confirmSteps(confirm, [
        CLEAN_IMPORT_WARNING,
        CLEAN_IMPORT_FINAL_CONFIRMATION,
      ]))
    ) {
      return;
    }

    setCleanImport(checked);
  }

  return {
    files,
    loading,
    response,
    error,
    cleanImport,
    skipValidation,
    handleFileChange,
    handleImport,
    handleConfirmChargeRemovals,
    handleCleanImportChange,
    handleSkipValidationChange,
  };
}
