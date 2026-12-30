import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

import type { FilterSchema, FilterValues } from './crud-filters';

type ResourceFiltersProps = {
    action: string;
    filters: FilterSchema[];
    values?: FilterValues;
};

const filterInputClassName =
    'mt-1.5 block min-h-11 w-full min-w-0 rounded-lg border border-white/12 bg-[#0b101b] px-3 text-sm font-normal text-slate-100 outline-none placeholder:text-slate-500 scheme-dark focus:border-cyan-300/65 focus:ring-2 focus:ring-cyan-300/15';

function DateRangeFields({
    filter,
    initialFrom,
    initialTo,
}: {
    filter: FilterSchema;
    initialFrom: string;
    initialTo: string;
}) {
    const [from, setFrom] = useState(initialFrom);
    const [to, setTo] = useState(initialTo);

    return (
        <fieldset className="min-w-0 flex-auto sm:flex-none">
            <legend className="mb-2 text-xs font-semibold text-slate-200">{filter.label || filter.key}</legend>
            <div className="grid gap-3 sm:grid-cols-2">
                <label className="text-sm">
                    Desde
                    <input
                        name={`${filter.key}_from`}
                        type="date"
                        value={from}
                        max={to || undefined}
                        required={to !== ''}
                        onChange={(event) => setFrom(event.currentTarget.value)}
                        className={filterInputClassName}
                    />
                </label>
                <label className="text-sm">
                    Hasta
                    <input
                        name={`${filter.key}_to`}
                        type="date"
                        value={to}
                        min={from || undefined}
                        required={from !== ''}
                        onChange={(event) => setTo(event.currentTarget.value)}
                        className={filterInputClassName}
                    />
                </label>
            </div>
        </fieldset>
    );
}

export default function ResourceFilters({ action, filters, values }: ResourceFiltersProps) {
    const dateRanges = filters.filter((filter) => filter.kind === 'date' && filter.operator === 'range');
    const textFilters = filters.filter((filter) => filter.kind === 'text' && filter.operator !== 'in');
    if (dateRanges.length === 0 && textFilters.length === 0) {
        return null;
    }
    const hasValues = Object.values(values ?? {}).some((entries) => entries.some(Boolean));

    return (
        <Form action={action} method="get" className="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end">
            {({ processing }) => (
                <>
                    {textFilters.map((filter) => (
                        <label
                            key={filter.key}
                            className="w-full min-w-0 text-xs font-semibold text-slate-200 sm:max-w-xs"
                        >
                            {filter.label || filter.key}
                            <input
                                key={values?.[filter.key]?.[0]}
                                name={filter.key}
                                type="search"
                                placeholder="Escribí para buscar…"
                                defaultValue={values?.[filter.key]?.[0]}
                                className={filterInputClassName}
                            />
                        </label>
                    ))}
                    {dateRanges.map((filter) => {
                        const from = values?.[`${filter.key}_from`]?.[0] ?? '';
                        const to = values?.[`${filter.key}_to`]?.[0] ?? '';

                        return (
                            <DateRangeFields
                                key={`${filter.key}:${from}:${to}`}
                                filter={filter}
                                initialFrom={from}
                                initialTo={to}
                            />
                        );
                    })}
                    <div className="flex flex-wrap items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="inline-flex min-h-11 flex-1 items-center justify-center rounded-lg border border-white/12 bg-white/5 px-4 text-sm font-semibold text-slate-100 outline-none enabled:hover:bg-white/10 focus-visible:ring-2 focus-visible:ring-cyan-300 disabled:opacity-50 sm:flex-none"
                        >
                            Aplicar filtros
                        </button>
                        {hasValues && (
                            <Link
                                href={action}
                                className="inline-flex min-h-11 items-center justify-center rounded-lg px-1 text-sm font-medium text-cyan-200 outline-none hover:text-white focus-visible:ring-2 focus-visible:ring-cyan-300"
                            >
                                Limpiar
                            </Link>
                        )}
                    </div>
                </>
            )}
        </Form>
    );
}
