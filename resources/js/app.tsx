import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { startThemeSync } from './theme';

startThemeSync();

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
