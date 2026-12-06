import '@fontsource/anton/latin-400.css';
import '@fontsource/barlow/latin-500.css';
import '@fontsource/barlow/latin-600.css';
import '@fontsource/lilita-one/latin-400.css';
import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

// It's an app, not a web page: no browser context menu...
document.addEventListener('contextmenu', (event) => event.preventDefault());

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
