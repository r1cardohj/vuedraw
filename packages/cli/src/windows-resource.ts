const rtIcon = 3
const rtGroupIcon = 14

interface IconImage {
  entry: Buffer
  data: Buffer
}

function iconImages(source: Buffer): IconImage[] {
  if (source.length < 6 || source.readUInt16LE(0) !== 0 || source.readUInt16LE(2) !== 1) {
    throw new Error('Windows icon must be a valid ICO file')
  }
  const count = source.readUInt16LE(4)
  if (count === 0 || source.length < 6 + count * 16) throw new Error('Windows ICO file contains no images')
  return Array.from({ length: count }, (_, index) => {
    const at = 6 + index * 16
    const length = source.readUInt32LE(at + 8)
    const offset = source.readUInt32LE(at + 12)
    if (offset < 6 + count * 16 || offset + length > source.length) throw new Error('Windows ICO image data is invalid')
    return { entry: source.subarray(at, at + 16), data: source.subarray(offset, offset + length) }
  })
}

// COFF resource layout adapted from MyGo's MIT-licensed winres implementation:
// https://github.com/egoist/mygo/blob/main/cmd/mygo/winres.go
export function windowsIconResource(source: Buffer, architecture: 'amd64' | 'arm64'): Buffer {
  const machine = architecture === 'amd64' ? 0x8664 : 0xaa64
  const relocation = architecture === 'amd64' ? 0x0003 : 0x0002
  const images = iconImages(source)
  const group = Buffer.alloc(6 + images.length * 14)
  group.writeUInt16LE(1, 2)
  group.writeUInt16LE(images.length, 4)
  const resources = new Map<number, Map<number, Buffer>>([
    [rtIcon, new Map()],
    [rtGroupIcon, new Map([[1, group]])],
  ])
  images.forEach(({ entry, data }, index) => {
    const id = index + 1
    resources.get(rtIcon)!.set(id, data)
    const at = 6 + index * 14
    entry.copy(group, at, 0, 4)
    group.writeUInt16LE(entry.readUInt16LE(4) || 1, at + 4)
    group.writeUInt16LE(entry.readUInt16LE(6) || 32, at + 6)
    group.writeUInt32LE(data.length, at + 8)
    group.writeUInt16LE(id, at + 12)
  })

  const types = [...resources.keys()].sort((a, b) => a - b)
  const directorySize = (entries: number) => 16 + entries * 8
  let directoriesSize = directorySize(types.length)
  for (const type of types) directoriesSize += directorySize(resources.get(type)!.size) + resources.get(type)!.size * directorySize(1)
  const entriesAt = directoriesSize
  const count = types.reduce((total, type) => total + resources.get(type)!.size, 0)
  const dataAt = entriesAt + count * 16
  const raw = Buffer.alloc(dataAt)
  const relocations: number[] = []
  const chunks: Buffer[] = []
  let dataSize = 0
  let nextDirectory = directorySize(types.length)
  let entryAt = entriesAt
  raw.writeUInt16LE(types.length, 14)

  const directory = (at: number, entries: number) => raw.writeUInt16LE(entries, at + 14)
  for (let index = 0; index < types.length; index++) {
    const type = types[index]!
    const ids = [...resources.get(type)!.keys()].sort((a, b) => a - b)
    raw.writeUInt32LE(type, 16 + index * 8)
    raw.writeUInt32LE((nextDirectory | 0x80000000) >>> 0, 20 + index * 8)
    const idDirectory = nextDirectory
    directory(idDirectory, ids.length)
    nextDirectory += directorySize(ids.length)
    for (let idIndex = 0; idIndex < ids.length; idIndex++) {
      const id = ids[idIndex]!
      raw.writeUInt32LE(id, idDirectory + 16 + idIndex * 8)
      raw.writeUInt32LE((nextDirectory | 0x80000000) >>> 0, idDirectory + 20 + idIndex * 8)
      directory(nextDirectory, 1)
      raw.writeUInt32LE(0x0409, nextDirectory + 16)
      raw.writeUInt32LE(entryAt, nextDirectory + 20)
      nextDirectory += directorySize(1)
      while (dataSize % 8 !== 0) {
        chunks.push(Buffer.alloc(1))
        dataSize++
      }
      const data = resources.get(type)!.get(id)!
      raw.writeUInt32LE(dataAt + dataSize, entryAt)
      raw.writeUInt32LE(data.length, entryAt + 4)
      relocations.push(entryAt)
      entryAt += 16
      chunks.push(data)
      dataSize += data.length
    }
  }
  const sectionParts = [raw, ...chunks]
  let sectionSize = dataAt + dataSize
  if (sectionSize % 4 !== 0) {
    const padding = 4 - sectionSize % 4
    sectionParts.push(Buffer.alloc(padding))
    sectionSize += padding
  }
  const section = Buffer.concat(sectionParts, sectionSize)
  const rawAt = 20 + 40
  const relocationsAt = rawAt + section.length
  const symbolsAt = relocationsAt + relocations.length * 10
  const output = Buffer.alloc(symbolsAt + 18 + 4)
  output.writeUInt16LE(machine, 0)
  output.writeUInt16LE(1, 2)
  output.writeUInt32LE(symbolsAt, 8)
  output.writeUInt32LE(1, 12)
  output.write('.rsrc', 20, 'ascii')
  output.writeUInt32LE(section.length, 36)
  output.writeUInt32LE(rawAt, 40)
  output.writeUInt32LE(relocationsAt, 44)
  output.writeUInt16LE(relocations.length, 52)
  output.writeUInt32LE(0x40000040, 56)
  section.copy(output, rawAt)
  relocations.forEach((at, index) => {
    const relocationAt = relocationsAt + index * 10
    output.writeUInt32LE(at, relocationAt)
    output.writeUInt32LE(0, relocationAt + 4)
    output.writeUInt16LE(relocation, relocationAt + 8)
  })
  output.write('.rsrc', symbolsAt, 'ascii')
  output.writeUInt32LE(0, symbolsAt + 8)
  output.writeInt16LE(1, symbolsAt + 12)
  output.writeUInt16LE(0, symbolsAt + 14)
  output.writeUInt8(3, symbolsAt + 16)
  output.writeUInt8(0, symbolsAt + 17)
  output.writeUInt32LE(4, symbolsAt + 18)
  return output
}
