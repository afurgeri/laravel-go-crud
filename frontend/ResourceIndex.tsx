import { Form, Head, Link } from '@inertiajs/react';
import { useId } from 'react';
import type { ReactNode } from 'react';

import type { FilterSchema, FilterValues } from './crud-filters';
import ResourceFilters from './ResourceFilters';

type ResourceRow = {
    id: number;
    name: string;
};

export type ResourcePagination = {
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
    total?: number;
};

type ResourceIndexProps<Row extends ResourceRow> = {
    basePath: string;
    title: string;
    sectionLabel?: string;
    description?: string;
    createLabel: string;
    emptyMessage: string;
    columns: { label: string; render: (row: Row) => ReactNode }[];
    rows: Row[];
    filters?: FilterSchema[];
    filterValues?: FilterValues;
    pagination?: ResourcePagination;
};

export default function ResourceIndex<Row extends ResourceRow>({
    basePath,
    title,
    sectionLabel = 'Administración',
    description,
    createLabel,
    emptyMessage,
    columns,
    rows,
    filters = [],
    filterValues,
    pagination,
}: ResourceIndexProps<Row>) {
    const headingID = useId();
    const resultCount = pagination?.total ?? rows.length;
    const hasFilters = filters.some((filter) =>
        filter.operator === 'range'
            ? filterValues?.[`${filter.key}_from`]?.[0] || filterValues?.[`${filter.key}_to`]?.[0]
            : filterValues?.[filter.key]?.some(Boolean),
    );

    return (
        <>
            <Head title={title} />
            <header className="mb-6 flex flex-col gap-5 sm:mb-8 sm:flex-row sm:items-end sm:justify-between">
                <div className="min-w-0">
                    <p className="mb-3 flex items-center gap-2 text-[0.6875rem] font-semibold tracking-[0.18em] text-cyan-200 uppercase">
                        <span aria-hidden="true" className="size-1.5 rounded-full bg-cyan-300" />
                        {sectionLabel}
                    </p>
                    <h1 id={headingID} className="text-3xl font-semibold tracking-tight sm:text-4xl">
                        {title}
                    </h1>
                    {description && (
                        <p className="mt-2 max-w-xl text-sm leading-relaxed text-slate-400">{description}</p>
                    )}
                </div>
                <Link
                    href={`${basePath}/create`}
                    className="inline-flex min-h-11 shrink-0 items-center justify-center gap-2 rounded-lg bg-cyan-300 px-4 text-sm font-semibold text-slate-950 shadow-sm shadow-cyan-950/30 outline-none transition-colors hover:bg-cyan-200 focus-visible:ring-2 focus-visible:ring-cyan-300 focus-visible:ring-offset-2 focus-visible:ring-offset-slate-950"
                >
                    <svg
                        aria-hidden="true"
                        className="size-4"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                    >
                        <path d="M12 5v14M5 12h14" />
                    </svg>
                    {createLabel}
                </Link>
            </header>

            <section className="overflow-hidden rounded-2xl border border-white/10 bg-[#101725] shadow-xl shadow-black/15">
                <div className="border-b border-white/8 px-3 py-4 sm:px-5">
                    <div className="flex items-center justify-between gap-3">
                        <h2 className="text-sm font-semibold text-slate-100">Listado</h2>
                        <span className="rounded-full bg-white/6 px-2.5 py-1 text-xs font-medium text-slate-300 tabular-nums">
                            {resultCount} {resultCount === 1 ? 'registro' : 'registros'}
                        </span>
                    </div>
                    <ResourceFilters action={basePath} filters={filters} values={filterValues} />
                </div>
                <div className="overflow-x-auto">
                    <table aria-labelledby={headingID} className="w-full text-left text-sm">
                        <thead className="border-b border-white/8 bg-white/3 text-left text-xs text-slate-300">
                            <tr>
                                {columns.map((column) => (
                                    <th key={column.label} scope="col" className="px-3 py-3 font-medium sm:px-5">
                                        {column.label}
                                    </th>
                                ))}
                                <th scope="col" className="w-24 px-3 py-3 text-right font-medium sm:w-32 sm:px-5">
                                    Acciones
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-white/6">
                            {rows.map((row) => (
                                <tr key={row.id} className="transition-colors hover:bg-white/4 focus-within:bg-white/4">
                                    {columns.map((column, index) => (
                                        <td
                                            key={column.label}
                                            className={`px-3 py-3 break-words sm:px-5 ${index === 0 ? 'font-medium text-slate-100' : 'text-slate-300'}`}
                                        >
                                            {column.render(row)}
                                        </td>
                                    ))}
                                    <td className="px-2 py-2 text-right whitespace-nowrap sm:px-5">
                                        <Link
                                            href={`${basePath}/${row.id}/edit`}
                                            aria-label={`Editar a ${row.name}`}
                                            title="Editar"
                                            className="inline-flex size-10 items-center justify-center rounded-lg align-middle text-slate-300 hover:bg-cyan-300/10 hover:text-cyan-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-300"
                                        >
                                            <svg
                                                aria-hidden="true"
                                                className="size-4"
                                                viewBox="0 0 24 24"
                                                fill="none"
                                                stroke="currentColor"
                                                strokeWidth="2"
                                                strokeLinecap="round"
                                                strokeLinejoin="round"
                                            >
                                                <path d="m16 4 4 4M4 20l4.5-1 12-12a2.8 2.8 0 0 0-4-4l-12 12L4 20z" />
                                            </svg>
                                        </Link>
                                        <Form
                                            action={`${basePath}/${row.id}`}
                                            method="delete"
                                            className="inline-flex align-middle sm:ml-1"
                                        >
                                            {({ processing }) => (
                                                <button
                                                    type="submit"
                                                    aria-label={`Eliminar a ${row.name}`}
                                                    title="Eliminar"
                                                    disabled={processing}
                                                    onClick={(event) => {
                                                        if (
                                                            !window.confirm(
                                                                `¿Eliminar a ${row.name}? Esta acción no se puede deshacer.`,
                                                            )
                                                        ) {
                                                            event.preventDefault();
                                                        }
                                                    }}
                                                    className="inline-flex size-10 items-center justify-center rounded-lg text-slate-400 enabled:hover:bg-rose-400/10 enabled:hover:text-rose-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-rose-300 disabled:opacity-50"
                                                >
                                                    <svg
                                                        aria-hidden="true"
                                                        className="size-4"
                                                        viewBox="0 0 24 24"
                                                        fill="none"
                                                        stroke="currentColor"
                                                        strokeWidth="2"
                                                        strokeLinecap="round"
                                                        strokeLinejoin="round"
                                                    >
                                                        <path d="M3 6h18m-2 0-1 14H6L5 6m4 0V3h6v3m-5 4v6m4-6v6" />
                                                    </svg>
                                                </button>
                                            )}
                                        </Form>
                                    </td>
                                </tr>
                            ))}
                            {rows.length === 0 && (
                                <tr>
                                    <td
                                        colSpan={columns.length + 1}
                                        className="px-4 py-14 text-center text-sm text-slate-300"
                                    >
                                        <span className="mx-auto mb-3 grid size-10 place-items-center rounded-xl border border-white/10 bg-white/4 text-slate-400">
                                            <svg
                                                aria-hidden="true"
                                                className="size-5"
                                                viewBox="0 0 24 24"
                                                fill="none"
                                                stroke="currentColor"
                                                strokeWidth="1.5"
                                                strokeLinecap="round"
                                                strokeLinejoin="round"
                                            >
                                                <path d="M5 5h14v14H5z M8 9h8m-8 4h8m-8 3h4" />
                                            </svg>
                                        </span>
                                        {hasFilters ? 'No hay registros que coincidan con los filtros.' : emptyMessage}
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {pagination && (pagination.prev_page_url || pagination.next_page_url) && (
                    <nav
                        aria-label="Paginación"
                        className="flex flex-wrap items-center justify-between gap-3 border-t border-white/8 px-3 py-3 text-sm sm:px-5"
                    >
                        <span className="text-xs text-slate-400 tabular-nums sm:text-sm">
                            Página {pagination.current_page} de {pagination.last_page}
                        </span>
                        <div className="flex gap-2">
                            {pagination.prev_page_url && (
                                <Link
                                    href={pagination.prev_page_url}
                                    className="inline-flex min-h-9 items-center rounded-lg border border-white/12 px-3 text-sm font-medium text-slate-200 outline-none hover:bg-white/8 focus-visible:ring-2 focus-visible:ring-cyan-300"
                                >
                                    Anterior
                                </Link>
                            )}
                            {pagination.next_page_url && (
                                <Link
                                    href={pagination.next_page_url}
                                    className="inline-flex min-h-9 items-center rounded-lg border border-white/12 px-3 text-sm font-medium text-slate-200 outline-none hover:bg-white/8 focus-visible:ring-2 focus-visible:ring-cyan-300"
                                >
                                    Siguiente
                                </Link>
                            )}
                        </div>
                    </nav>
                )}
            </section>
        </>
    );
}
