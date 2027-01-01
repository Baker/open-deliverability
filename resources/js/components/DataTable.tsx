import type { ReactNode } from 'react';

import { tableInnerClass, tableWrapClass } from '../ui';

export default function DataTable({ children }: { children: ReactNode }) {
    return (
        <div className={tableWrapClass}>
            <div className={tableInnerClass}>
                <table className="w-full text-left">{children}</table>
            </div>
        </div>
    );
}
