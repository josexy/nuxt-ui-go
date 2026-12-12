import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import path from 'node:path'
const root = fileURLToPath(new URL('../../', import.meta.url))
const env = { ...process.env, CGO_ENABLED: '0' }
delete env.GOOS
delete env.GOARCH
const work = path.join(root, '.work', 'website')
mkdirSync(work, { recursive: true })
// Compile the actual programs offered by the website's Copy button.
const { components } = JSON.parse(
  readFileSync(path.join(root, 'website/app/data/catalog.json'), 'utf8')
)
const snippets = mkdtempSync(path.join(work, 'snippets-'))
for (const { id, source } of components) {
  if (!/^[a-z0-9-]+$/.test(id) || !source) throw new Error(`Invalid example: ${id}`)
  mkdirSync(path.join(snippets, id))
  writeFileSync(path.join(snippets, id, 'main.go'), source)
}
execFileSync(
  'go',
  ['build', '-p', '2', `./${path.relative(root, snippets).replaceAll('\\', '/')}/...`],
  {
    cwd: root,
    env,
    stdio: 'inherit'
  }
)
console.log('Every standalone example compiles against the public library')
const configured = mkdtempSync(path.join(work, 'configured-'))
try {
  execFileSync(
    'go',
    [
      'test',
      './internal/showcase/...',
      '-run',
      'TestAllFieldEditorsUpdateRealViews|TestClearedFieldSources|TestNestedFieldSources|TestBlackPrimaryConfiguration',
      '-count=1'
    ],
    {
      cwd: root,
      env: { ...env, SHOWCASE_SNIPPETS_DIR: configured },
      stdio: 'inherit'
    }
  )
  // Test-name drift must fail instead of silently checking only a few unrelated
  // examples. Reports include zero for components with no corresponding fields.
  const componentIDs = JSON.parse(
    readFileSync(path.join(root, 'internal/showcase/catalog.json'), 'utf8')
  ).map(component => component.id)
  if (componentIDs.length !== components.length) throw new Error('Incomplete example catalog')
  const fieldReport = JSON.parse(readFileSync(path.join(configured, 'field-report.json'), 'utf8'))
  const nestedReport = JSON.parse(readFileSync(path.join(configured, 'nested-report.json'), 'utf8'))
  let fieldCases = 0
  let nestedCases = 0
  for (const id of componentIDs) {
    if (!components.some(component => component.id === id))
      throw new Error(`Missing example: ${id}`)
    const cases = readdirSync(path.join(configured, id))
    const fields = cases.filter(name => name.startsWith('field_') || name.startsWith('data_'))
    const nested = cases.filter(name => name.startsWith('nested_'))
    if (
      !cases.includes('cleared') ||
      fields.length !== fieldReport[id] ||
      nested.length !== nestedReport[id]
    ) {
      throw new Error(`${id}: missing field, cleared or nested configuration tests`)
    }
    fieldCases += fields.length
    nestedCases += nested.length
  }
  console.log(
    `Generated ${fieldCases} field/data and ${nestedCases} nested cases across ${componentIDs.length} components`
  )
  // go vet type-checks each configured program against
  // the compiled library without compiling it, which is several times faster than
  // go test. These analyzers are the subset go test runs by default.
  const vetAnalyzers = [
    'atomic',
    'bools',
    'buildtag',
    'directive',
    'errorsas',
    'ifaceassert',
    'nilfunc',
    'printf',
    'stdversion',
    'stringintconv',
    'tests'
  ]
  execFileSync(
    'go',
    [
      'vet',
      ...vetAnalyzers.map(name => `-${name}`),
      `./${path.relative(root, configured).replaceAll('\\', '/')}/...`
    ],
    {
      cwd: root,
      env,
      stdio: ['ignore', 'pipe', 'inherit']
    }
  )
  console.log(
    'Every generated supported-field, cleared, nested and data example type-checks against the public library'
  )
} finally {
  if (path.resolve(path.dirname(configured)) !== path.resolve(work)) {
    throw new Error(`Refusing to remove configuration output outside ${work}`)
  }
  rmSync(configured, { recursive: true, force: true })
}
