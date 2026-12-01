import { appendFile, copyFile, readFile } from 'node:fs/promises'

const appendedBundleMagic = Buffer.from('VUEDRAWAPP0001\r\n', 'ascii')

export async function appendApplicationBundle(hostPath: string, bundlePath: string, outputPath: string): Promise<void> {
  const bundle = await readFile(bundlePath)
  const footer = Buffer.alloc(8 + appendedBundleMagic.length)
  footer.writeBigUInt64BE(BigInt(bundle.length), 0)
  appendedBundleMagic.copy(footer, 8)
  await copyFile(hostPath, outputPath)
  await appendFile(outputPath, Buffer.concat([bundle, footer]))
}
