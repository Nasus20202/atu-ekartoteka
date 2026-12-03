import { NextRequest, NextResponse } from 'next/server';
import { gunzipSync } from 'zlib';

import { requireAdmin } from '@/lib/framework/auth/require-admin';
import { getRequestNow } from '@/lib/framework/request-now';
import { processBatchImport } from '@/lib/import/use-cases/process-batch-import';
import { parseConfirmedChargeRemovals } from '@/lib/import/validation/confirmed-removals';
import { createLogger } from '@/lib/platform/logging/logger';
import { getErrorMessage } from '@/lib/shared/utils/error-message';

const logger = createLogger('api:admin:import');

export const runtime = 'nodejs';

export async function POST(req: NextRequest) {
  try {
    // Check authentication first
    const { session, response } = await requireAdmin(
      'Unauthorized import attempt'
    );
    if (response) return response;

    const contentType = req.headers.get('content-type') || '';
    let files: File[];

    // Handle both JSON (base64) and FormData (multipart) formats
    let cleanImport = false;
    let skipValidation = false;
    let confirmedChargeRemovals: Record<string, number> = {};

    if (contentType.includes('application/json')) {
      // JSON format with base64 encoded files
      const body = await req.json();
      const fileData = body.files as Array<{
        path: string;
        name: string;
        content: string;
      }>;
      cleanImport = body.cleanImport === true;
      skipValidation = body.skipValidation === true;
      confirmedChargeRemovals = parseConfirmedChargeRemovals(
        body.confirmedChargeRemovals
      );

      if (!fileData || fileData.length === 0) {
        return NextResponse.json(
          { error: 'Nie przesłano plików' },
          { status: 400 }
        );
      }

      // Convert base64 to File objects (decompress gzipped content)
      files = fileData.map((fileInfo) => {
        const compressedBuffer = Buffer.from(fileInfo.content, 'base64');
        const decompressedBuffer = gunzipSync(compressedBuffer);
        return new File([decompressedBuffer], fileInfo.path, {
          type: 'application/octet-stream',
        });
      });
    } else {
      // FormData format (multipart)
      const formData = await req.formData();
      files = formData.getAll('files') as File[];
    }

    logger.info(
      {
        adminId: session.user.id,
        fileCount: files.length,
        cleanImport,
        skipValidation,
      },
      'Import initiated'
    );

    if (!files || files.length === 0) {
      return NextResponse.json(
        { error: 'Nie przesłano plików' },
        { status: 400 }
      );
    }

    const result = await processBatchImport(files, {
      cleanImport,
      skipValidation,
      confirmedChargeRemovals,
      now: await getRequestNow(),
    });

    logger.info(
      { adminId: session.user.id, hoaCount: result.results.length },
      'Import completed'
    );

    return NextResponse.json(result);
  } catch (error) {
    logger.error({ error }, 'Import error');
    return NextResponse.json(
      {
        error: 'Import nie powiódł się',
        message: getErrorMessage(error),
      },
      { status: 500 }
    );
  }
}
