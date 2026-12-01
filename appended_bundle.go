package vuedraw

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const appendedBundleMagic = "VUEDRAWAPP0001\r\n"
const appendedBundleFooterSize = 24

func readAppendedBundle(executablePath string) (string, error) {
	file, err := os.Open(executablePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if info.Size() < appendedBundleFooterSize {
		return "", nil
	}
	footer := make([]byte, appendedBundleFooterSize)
	if _, err := file.Seek(-appendedBundleFooterSize, io.SeekEnd); err != nil {
		return "", err
	}
	if _, err := io.ReadFull(file, footer); err != nil {
		return "", err
	}
	if string(footer[8:]) != appendedBundleMagic {
		return "", nil
	}

	length := binary.BigEndian.Uint64(footer[:8])
	if length > uint64(info.Size()-appendedBundleFooterSize) {
		return "", fmt.Errorf("invalid appended bundle length %d", length)
	}
	offset := info.Size() - appendedBundleFooterSize - int64(length)
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return "", err
	}
	bundle := make([]byte, int(length))
	if _, err := io.ReadFull(file, bundle); err != nil {
		return "", err
	}
	return string(bundle), nil
}
