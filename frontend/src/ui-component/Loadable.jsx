import { Suspense, lazy } from 'react';

// project imports
import Loader from './Loader';

function isChunkLoadError(err) {
  const msg = String(err?.message || err || '');
  return (
    msg.includes('Failed to fetch dynamically imported module') ||
    msg.includes('Importing a module script failed') ||
    msg.includes('error loading dynamically imported module')
  );
}

async function importWithRetry(loader) {
  let lastErr;
  for (let attempt = 0; attempt < 3; attempt++) {
    try {
      const mod = await loader();
      try {
        window.sessionStorage.removeItem(`chunk-reload:${window.location.pathname}`);
      } catch {
        // ignore
      }
      return mod;
    } catch (err) {
      lastErr = err;
      if (!isChunkLoadError(err)) throw err;
      if (attempt < 2) {
        await new Promise((resolve) => window.setTimeout(resolve, 250 * (attempt + 1)));
        continue;
      }
      // Setelah retry gagal (mis. index.html lama menunjuk chunk hash lama),
      // reload sekali untuk mengambil index.html terbaru.
      try {
        const key = `chunk-reload:${window.location.pathname}`;
        if (!window.sessionStorage.getItem(key)) {
          window.sessionStorage.setItem(key, '1');
          window.location.reload();
          return new Promise(() => {});
        }
      } catch {
        // ignore
      }
      throw err;
    }
  }
  throw lastErr;
}

export default function Loadable(ComponentOrLoader) {
  const Component = typeof ComponentOrLoader === 'function' ? lazy(() => importWithRetry(ComponentOrLoader)) : ComponentOrLoader;
  const WrappedComponent = (props) => (
    <Suspense fallback={<Loader />}>
      <Component {...props} />
    </Suspense>
  );

  return WrappedComponent;
}
