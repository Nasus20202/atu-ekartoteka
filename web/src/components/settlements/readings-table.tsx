import { useTable } from '@tanstack/react-table';

import { SETTLEMENT_PARAMS } from '@/components/settlements/settlement-view-key';
import { useSettlementParams } from '@/components/settlements/use-settlement-params';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Select } from '@/components/ui/select';
import { SortableTableHeader } from '@/components/ui/sortable-table-header';
import { Table, TableBody, TableCell, TableRow } from '@/components/ui/table';
import {
  SORTABLE_TABLE_FEATURES,
  sortableColumnHelper,
  useTableSorting,
} from '@/hooks/use-table-sorting';
import type {
  ApartmentSettlementsDto,
  MeterReadingDto,
} from '@/lib/settlements/dto/settlement-view-dto';
import { formatDay } from '@/lib/settlements/rules/format';
import { formatVolume } from '@/lib/settlements/rules/view-format';

const ALL_METERS = '';
const END_ALIGNED = new Set<string>([
  'startDate',
  'startValue',
  'endDate',
  'endValue',
  'consumption',
]);

const helper = sortableColumnHelper<MeterReadingDto>();
const COLUMNS = helper.columns([
  helper.accessor('device', {
    id: 'device',
    header: 'Urządzenie',
    cell: ({ row }) => (
      <>
        <div>{row.original.label}</div>
        <div className="text-muted-foreground">{row.original.device}</div>
      </>
    ),
  }),
  helper.accessor('serialNumber', { header: 'Nr seryjny' }),
  helper.accessor('startDate', {
    header: 'Data pocz.',
    cell: (info) => formatDay(info.getValue()),
  }),
  helper.accessor('startValue', {
    header: 'Stan pocz.',
    cell: (info) => formatVolume(info.getValue()),
  }),
  helper.accessor('endDate', {
    header: 'Data końc.',
    cell: (info) => formatDay(info.getValue()),
  }),
  helper.accessor('endValue', {
    header: 'Stan końc.',
    cell: (info) => formatVolume(info.getValue()),
  }),
  helper.accessor('consumption', {
    header: 'Zużycie',
    cell: ({ row }) =>
      formatVolume(row.original.consumption, row.original.unit),
  }),
]);

type Props = Pick<
  ApartmentSettlementsDto,
  'readings' | 'readingMeters' | 'readingsQuery'
>;

export function ReadingsTable({
  readings,
  readingMeters,
  readingsQuery,
}: Props) {
  const { update } = useSettlementParams();
  const { meter, sort } = readingsQuery;
  const table = useTable({
    features: SORTABLE_TABLE_FEATURES,
    columns: COLUMNS,
    data: readings,
    getRowId: (reading) => reading.id,
    ...useTableSorting({
      sort,
      onSort: (next) =>
        update({
          [SETTLEMENT_PARAMS.readingSort]: next.key,
          [SETTLEMENT_PARAMS.readingOrder]: next.direction,
        }),
    }),
  });
  const options = [
    { value: ALL_METERS, label: 'Wszystkie liczniki' },
    ...readingMeters.map(({ device, label }) => ({
      value: device,
      label: device === label ? device : `${label} (${device})`,
    })),
  ];

  return (
    <Card>
      <CardHeader className="flex-row flex-wrap items-center justify-between gap-3 space-y-0 pb-2">
        <h2 className="font-semibold">Odczyty</h2>
        {(readingMeters.length > 1 || meter) && (
          <Select
            aria-label="Licznik"
            className="w-64 max-w-full"
            value={meter ?? ALL_METERS}
            options={options}
            onValueChange={(next) =>
              update({ [SETTLEMENT_PARAMS.meter]: next || null })
            }
          />
        )}
      </CardHeader>
      <CardContent>
        <Table aria-label="Odczyty" className="min-w-[820px] tabular-nums">
          <SortableTableHeader
            table={table}
            headClassName={(id) =>
              END_ALIGNED.has(id) ? 'text-right' : undefined
            }
          />
          {/* Keyed so the rows animate in; the headers keep the focus */}
          <TableBody
            key={`${meter}-${sort.key}-${sort.direction}`}
            className="motion-safe:animate-view-switch motion-reduce:animate-none"
          >
            {table.getRowModel().rows.map((row) => (
              <TableRow key={row.id}>
                {row.getAllCells().map((cell) => (
                  <TableCell
                    key={cell.id}
                    className={
                      END_ALIGNED.has(cell.column.id) ? 'text-right' : undefined
                    }
                  >
                    <table.FlexRender cell={cell} />
                  </TableCell>
                ))}
              </TableRow>
            ))}
            {readings.length === 0 && (
              <TableRow>
                <TableCell
                  colSpan={COLUMNS.length}
                  className="text-center text-muted-foreground"
                >
                  Brak odczytów wybranego licznika.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  );
}
