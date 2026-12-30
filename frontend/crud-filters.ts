export type FilterSchema = {
    key: string;
    label?: string;
    kind: string;
    operator: string;
};

export type FilterValues = Record<string, string[]>;
