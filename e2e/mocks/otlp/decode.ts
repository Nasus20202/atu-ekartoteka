/**
 * Turns an OTLP/HTTP protobuf export into the OTLP/HTTP JSON shape the specs
 * read: lowerCamelCase keys, hex trace and span ids, 64-bit integers as
 * strings and absent fields left out.
 */

import protobuf from 'protobufjs';
import { fileURLToPath } from 'url';

import type { OtlpSignal } from '../constants';

type Json = Record<string, unknown>;

const REQUEST_TYPES: Record<OtlpSignal, string> = {
  traces: 'otlp.ExportTraceServiceRequest',
  metrics: 'otlp.ExportMetricsServiceRequest',
  logs: 'otlp.ExportLogsServiceRequest',
};

// OTLP/JSON writes these bytes fields as hex, every other bytes field as base64
const HEX_ID_KEYS = new Set(['traceId', 'spanId', 'parentSpanId']);

const OTLP_PROTO_FILE = fileURLToPath(new URL('./otlp.proto', import.meta.url));

const root = protobuf.loadSync(OTLP_PROTO_FILE);

const TO_OBJECT_OPTIONS: protobuf.IConversionOptions = {
  longs: String,
  enums: Number,
  bytes: String,
  defaults: false,
  arrays: true,
};

function hexIds(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(hexIds);
  if (value === null || typeof value !== 'object') return value;
  return Object.fromEntries(
    Object.entries(value as Json).map(([key, item]) => [
      key,
      HEX_ID_KEYS.has(key) && typeof item === 'string'
        ? Buffer.from(item, 'base64').toString('hex')
        : hexIds(item),
    ])
  );
}

export function decodeOtlpProtobuf(signal: OtlpSignal, body: Buffer): Json {
  const type = root.lookupType(REQUEST_TYPES[signal]);
  const message = type.decode(body);
  return hexIds(type.toObject(message, TO_OBJECT_OPTIONS)) as Json;
}
