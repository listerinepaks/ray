const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const ts = require('typescript');

const root = path.resolve(__dirname, '../..');
for (const relative of ['ray-web/src/api.ts', 'ray-mobile/lib/api.ts']) {
  const source = fs.readFileSync(path.join(root, relative), 'utf8');
  const parsed = ts.createSourceFile(relative, source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS);
  const declaration = parsed.statements.find((node) => ts.isFunctionDeclaration(node) && node.name?.text === 'mediaUrl');
  assert.ok(declaration, `mediaUrl missing in ${relative}`);
  const isolated = declaration.getText(parsed).replace(/^export\s+/, '');
  const js = ts.transpileModule(isolated, { compilerOptions: { target: ts.ScriptTarget.ES2020 } }).outputText;
  const context = { getApiBase: () => 'https://example.invalid' };
  vm.runInNewContext(js, context);
  const signed = 'https://storage.example.invalid/bucket/synthetic.jpg?X-Amz-Signature=synthetic';
  assert.equal(context.mediaUrl(signed), signed, `${relative}: signed URL`);
  assert.equal(context.mediaUrl('/media/synthetic.jpg'), 'https://example.invalid/media/synthetic.jpg', `${relative}: local URL`);
  assert.equal(context.mediaUrl('media/synthetic-thumbnail.jpg'), 'https://example.invalid/media/synthetic-thumbnail.jpg', `${relative}: relative thumbnail`);
  assert.equal(context.mediaUrl('people/synthetic-avatar.jpg'), 'https://example.invalid/people/synthetic-avatar.jpg', `${relative}: raw sharing-user avatar key`);
  assert.equal(context.mediaUrl(null), '', `${relative}: missing image`);
  process.stdout.write(`${relative}: synthetic URL cases passed\n`);
}
