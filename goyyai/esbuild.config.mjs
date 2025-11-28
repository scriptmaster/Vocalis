import esbuild from 'esbuild';
import http from 'http';
import https from 'https';
import path from 'path';
import { fileURLToPath } from 'url';

// Simple HTTP loader plugin that lets esbuild import modules directly from
// URLs like https://esm.sh/react. This is adapted from esbuild's own examples
// and extended so bare imports for react / react-dom are resolved through
// https://esm.sh/<imported-name>.
const httpLoaderPlugin = {
  name: 'http-loader',
  setup(build) {
    const cache = new Map();

    // Redirect bare imports for React to esm.sh.
    build.onResolve({ filter: /^(react|react-dom)$/ }, args => {
      const url = `https://esm.sh/${args.path}`;
      return { path: url, namespace: 'http-url' };
    });

    // Resolve any direct URL imports.
    build.onResolve({ filter: /^https?:\/\// }, args => ({
      path: args.path,
      namespace: 'http-url',
    }));

    // Resolve relative imports within the http-url namespace.
    build.onResolve({ filter: /.*/, namespace: 'http-url' }, args => {
      const base = new URL(args.importer);
      const url = new URL(args.path, base);
      return { path: url.toString(), namespace: 'http-url' };
    });

    // Load contents from the network with a tiny in-memory cache.
    build.onLoad({ filter: /.*/, namespace: 'http-url' }, async args => {
      if (cache.has(args.path)) return cache.get(args.path);
      const contents = await fetchURL(args.path);
      const result = { contents, loader: 'js' };
      cache.set(args.path, result);
      return result;
    });
  },
};

function fetchURL(url) {
  return new Promise((resolve, reject) => {
    const lib = url.startsWith('https://') ? https : http;
    lib
      .get(url, res => {
        if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
          // Follow redirects (common on esm.sh)
          return resolve(fetchURL(res.headers.location));
        }
        if (res.statusCode !== 200) {
          reject(new Error(`GET ${url} failed: ${res.statusCode}`));
          return;
        }
        let data = '';
        res.setEncoding('utf8');
        res.on('data', chunk => {
          data += chunk;
        });
        res.on('end', () => resolve(data));
      })
      .on('error', reject);
  });
}

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const entry = path.join(__dirname, 'frontend', 'src', 'main.tsx');

await esbuild
  .build({
    entryPoints: [entry],
    bundle: true,
    minify: true,
    sourcemap: true,
    outfile: path.join(__dirname, 'public', 'bundle.min.js'),
    jsx: 'automatic',
    loader: {
      '.tsx': 'tsx',
      '.ts': 'ts',
      '.css': 'css',
    },
    define: {
      'process.env.NODE_ENV': '"production"',
    },
    plugins: [httpLoaderPlugin],
  })
  .catch(err => {
    console.error(err);
    process.exit(1);
  });


