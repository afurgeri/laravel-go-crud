import { Form, Link } from '@inertiajs/react';

type ResourceField = {
    name: string;
    label: string;
} & ({ type: 'text'; initialValue?: string; required?: boolean } | { type: 'checkbox'; initialValue?: boolean });

export type FormSchema = {
    fields: ResourceField[];
};

type ResourceFormProps = {
    action: string;
    method: 'post' | 'patch';
    cancelHref: string;
    fields: ResourceField[];
    initialValues?: Record<string, unknown>;
    submitLabel: string;
};

export default function ResourceForm({
    action,
    method,
    cancelHref,
    fields,
    initialValues,
    submitLabel,
}: ResourceFormProps) {
    return (
        <Form
            action={action}
            method={method}
            transform={(data) => {
                const values = { ...data };
                for (const field of fields) {
                    if (field.type === 'checkbox') {
                        values[field.name] = data[field.name] === 'true';
                    }
                }
                return values;
            }}
            className="mt-6 max-w-lg rounded-xl border border-slate-800 bg-slate-900 p-5 sm:p-6"
        >
            {({ errors, processing }) => (
                <>
                    <div className="space-y-5">
                        {fields.map((field) => {
                            const initialValue = initialValues?.[field.name];
                            const error = errors[field.name];
                            const errorID = `${field.name}-error`;
                            const inputProps = {
                                name: field.name,
                                'aria-invalid': !!error,
                                'aria-describedby': error ? errorID : undefined,
                            };

                            return (
                                <div key={field.name}>
                                    {field.type === 'checkbox' ? (
                                        <label className="inline-flex items-center gap-2 text-sm font-medium">
                                            <input
                                                {...inputProps}
                                                type="checkbox"
                                                value="true"
                                                defaultChecked={
                                                    typeof initialValue === 'boolean'
                                                        ? initialValue
                                                        : field.initialValue
                                                }
                                                className="size-4 accent-cyan-300"
                                            />
                                            {field.label}
                                        </label>
                                    ) : (
                                        <label className="block text-sm font-medium">
                                            {field.label}
                                            <input
                                                {...inputProps}
                                                type="text"
                                                defaultValue={
                                                    typeof initialValue === 'string' ? initialValue : field.initialValue
                                                }
                                                required={field.required}
                                                className="mt-2 block w-full rounded-lg border border-slate-600 bg-slate-950 px-4 py-3 text-slate-50 outline-none transition-colors focus:border-cyan-300 focus:ring-2 focus:ring-cyan-300/20 aria-invalid:border-rose-400"
                                            />
                                        </label>
                                    )}
                                    {error && (
                                        <p id={errorID} role="alert" className="mt-2 text-sm text-rose-300">
                                            {error}
                                        </p>
                                    )}
                                </div>
                            );
                        })}
                    </div>

                    <div className="mt-6 flex flex-wrap items-center gap-4">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-lg bg-cyan-300 px-4 py-2 text-sm font-semibold text-slate-950 enabled:hover:bg-cyan-200 disabled:opacity-50"
                        >
                            {processing ? 'Guardando…' : submitLabel}
                        </button>
                        <Link href={cancelHref} className="text-sm font-medium text-slate-300 hover:text-slate-50">
                            Cancelar
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}
