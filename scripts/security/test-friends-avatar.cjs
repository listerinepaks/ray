const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const ts = require('typescript');
const React = require('react');
const { create, act } = require('react-test-renderer');

global.IS_REACT_ACT_ENVIRONMENT = true;
const root = path.resolve(__dirname, '../..');

function mediaUrl(file) {
  const source = fs.readFileSync(path.join(root, file), 'utf8');
  const parsed = ts.createSourceFile(file, source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS);
  const fn = parsed.statements.find(node => ts.isFunctionDeclaration(node) && node.name?.text === 'mediaUrl');
  const body = fn.getText(parsed).replace(/^export\s+/, '');
  const js = ts.transpileModule(body, { compilerOptions: { target: ts.ScriptTarget.ES2020 } }).outputText;
  const context = { getApiBase: () => 'https://example.invalid' };
  vm.runInNewContext(js, context);
  return context.mediaUrl;
}

function loadComponent(file, imports) {
  const source = fs.readFileSync(path.join(root, file), 'utf8');
  const compiled = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX, esModuleInterop: true } }).outputText;
  const module = { exports: {} };
  new Function('require', 'module', 'exports', compiled)((name) => {
    if (name in imports) return imports[name];
    if (name === 'react' || name === 'react/jsx-runtime') return require(name);
    throw new Error(`Unexpected import ${name}`);
  }, module, module.exports);
  return module.exports;
}

const blank = async () => {};
async function check(kind, avatar, expected) {
  const api = {
    acceptFriendRequest: blank, removeFriend: blank, sendFriendRequest: blank,
    fetchSharingUsers: async () => [{ id: 2, username: 'synthetic', person_id: 2, avatar }],
    fetchFriendships: async () => ({ accepted: [], pending_incoming: [], pending_outgoing: [] }),
    mediaUrl: mediaUrl(kind === 'web' ? 'ray-web/src/api.ts' : 'ray-mobile/lib/api.ts'),
  };
  let Component;
  if (kind === 'web') {
    const imports = { '../api': api, 'react-router-dom': { Link: ({ children }) => React.createElement('a', null, children) } };
    Component = () => React.createElement(loadComponent('ray-web/src/pages/Friends.tsx', imports).Friends, { meId: 1 });
  } else {
    const native = Object.fromEntries(['ActivityIndicator', 'Pressable', 'ScrollView', 'Text', 'TextInput', 'View'].map(x => [x, x]));
    native.StyleSheet = { create: value => value };
    const imports = {
      'expo-router': { useRouter: () => ({ push() {} }) },
      'expo-image': { Image: 'SyntheticImage' },
      'react-native': native,
      'react-native-safe-area-context': { useSafeAreaInsets: () => ({ bottom: 0 }) },
      '@/constants/theme': { fonts: {}, theme: {} },
      '@/contexts/AuthContext': { useAuth: () => ({ user: { id: 1 } }) },
      '@/lib/api': api,
      '@/lib/imageCache': { MEMORY_DISK_CACHE_POLICY: 'memory-disk' },
    };
    Component = loadComponent('ray-mobile/app/(app)/friends.tsx', imports).default;
  }
  let screen;
  await act(async () => { screen = create(React.createElement(Component)); });
  const image = screen.root.findByType(kind === 'web' ? 'img' : 'SyntheticImage');
  assert.equal(kind === 'web' ? image.props.src : image.props.source.uri, expected);
  await act(async () => screen.unmount());
}

(async () => {
  const raw = 'people/synthetic-avatar.jpg';
  const signed = 'https://storage.example.invalid/synthetic.jpg?X-Amz-Signature=synthetic';
  for (const kind of ['web', 'mobile']) {
    await check(kind, raw, 'https://example.invalid/people/synthetic-avatar.jpg');
    await check(kind, signed, signed);
    process.stdout.write(`${kind} friend candidate image uses raw and signed URLs as expected\n`);
  }
})().catch(error => { process.stderr.write(String(error) + '\n'); process.exitCode = 1; });
