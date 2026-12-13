import '@/fonts/fonts.css';
import '@/pages/globals.css';

import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { RouterProvider } from 'react-router';

import { createAppRouter } from '@/pages/router';
import { reloadOnceOnChunkError } from '@/platform/app/chunk-reload';

reloadOnceOnChunkError();

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={createAppRouter()} />
  </StrictMode>
);
