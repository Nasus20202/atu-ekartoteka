import '@/fonts/fonts.css';
import '@/pages/globals.css';

import { RouterProvider } from '@tanstack/react-router';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { createAppRouter } from '@/pages/router';
import { reloadOnceOnChunkError } from '@/platform/app/chunk-reload';

reloadOnceOnChunkError();

const router = createAppRouter();

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>
);
