interface Props {
  values: Record<string, string>;
}

export function Attributes({ values }: Props) {
  return (
    <dl className="grid gap-1">
      {Object.entries(values).map(([key, value]) => (
        <div
          key={key}
          className="grid grid-cols-[7rem_minmax(0,1fr)] md:grid-cols-[14rem_minmax(0,1fr)] gap-4"
        >
          <dt className="text-muted-foreground wrap-anywhere">{key}</dt>
          <dd className="wrap-anywhere whitespace-pre-wrap">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
