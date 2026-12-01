import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { expect, it } from 'vitest'
import { appendApplicationBundle } from '../src/single'

it('appends a bundle with its length and magic footer', async () => {
  const directory = await mkdtemp(path.join(tmpdir(), 'vuedraw-single-'))
  try {
    const host = path.join(directory, 'host.exe')
    const bundle = path.join(directory, 'app.js')
    const output = path.join(directory, 'counter.exe')
    await writeFile(host, 'host-bytes')
    await writeFile(bundle, 'application-source')

    await appendApplicationBundle(host, bundle, output)

    const contents = await readFile(output)
    expect(contents.subarray(0, 10).toString()).toBe('host-bytes')
    expect(contents.subarray(-16).toString('ascii')).toBe('VUEDRAWAPP0001\r\n')
    expect(contents.readBigUInt64BE(contents.length - 24)).toBe(BigInt(Buffer.byteLength('application-source')))
    expect(contents.subarray(10, -24).toString()).toBe('application-source')
  } finally {
    await rm(directory, { recursive: true, force: true })
  }
})
