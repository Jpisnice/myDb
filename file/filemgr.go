package file

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var ErrBlockOutOfBound = errors.New("block number out of bounds")

type FileMgr struct {
	blockSize   int
	dataDir     string
	openedFiles map[string]*os.File

	mu sync.Mutex
}

func NewFileMgr(dataDir string, blockSize int) *FileMgr {
	return &FileMgr{
		blockSize:   blockSize,
		dataDir:     dataDir,
		openedFiles: make(map[string]*os.File),
	}
}

// Read reads the contents of the specified block into the provided page.
func (fm *FileMgr) Read(blockID *BlockID, p *Page) (int, error) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	f, err := fm.getFile(blockID.Filename)
	if err != nil {
		return 0, err
	}

	info, err := f.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to stat file: %v", err)
	}
	offset := int64(blockID.Number * fm.blockSize)
	if offset >= info.Size() {
		return 0, ErrBlockOutOfBound
	}

	n, err := f.ReadAt(p.Bytes(), offset)
	if err != nil && err.Error() != "EOF" {
		return 0, fmt.Errorf("failed to read file: %v", err)
	}
	return n, nil
}

func (fm *FileMgr) Write(blockID *BlockID, p *Page) (int, error) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	f, err := fm.getFile(blockID.Filename)
	if err != nil {
		return 0, err
	}

	info, err := f.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to stat file: %v", err)
	}
	currentBlocks := int(info.Size()) / fm.blockSize
	maxAllowedBlock := currentBlocks
	if currentBlocks == 0 {
		maxAllowedBlock = 0
	}
	if blockID.Number > maxAllowedBlock {
		return 0, ErrBlockOutOfBound
	}

	n, err := f.WriteAt(p.Bytes(), int64(blockID.Number*fm.blockSize))
	if err != nil && err.Error() != "EOF" {
		return 0, fmt.Errorf("failed to write file: %v", err)
	}
	return n, nil
}

// Close closes all opened files.
func (fm *FileMgr) Close() error {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	for _, f := range fm.openedFiles {
		err := f.Close()
		if err != nil {
			return fmt.Errorf("failed to close files: %v", err)
		}
	}
	return nil
}

func (fm *FileMgr) getFile(filename string) (*os.File, error) {
	f, ok := fm.openedFiles[filename]
	var err error
	if !ok {
		f, err = os.OpenFile(filepath.Join(fm.dataDir, filename), os.O_RDWR|os.O_CREATE|os.O_SYNC, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open file: %v", err)
		}
		fm.openedFiles[filename] = f
	}
	return f, nil
}