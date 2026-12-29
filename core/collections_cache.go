package core

import (
	"errors"
	"sync"

	"github.com/pocketbase/dbx"
)

// popgres: the cached collections are reloaded by the transactions that change the
// collections (with their uncommitted state, because eg. a relation field could
// use a collection created by the same transaction) and in the background
// after a cluster change (with the committed state).

// errCollectionsTxInProgress is returned by reloadCommittedCollections when the cached
// collections can't be reloaded until the end of a transaction.
var errCollectionsTxInProgress = errors.New("the collections are being changed by a transaction")

// collectionsCacheState prevents the background reload from replacing
// the cached collections of the transactions in progress.
type collectionsCacheState struct {
	mu sync.Mutex

	// version is incremented on each change of the cached collections
	version int

	// txs are the transactions in progress that changed the cached collections
	txs map[*TxAppInfo]struct{}

	// skipped reports whether a background reload is waiting for the end of the transactions
	skipped bool
}

// begin returns the current version of the cached collections, or false
// if the reload must wait for a transaction in progress.
func (s *collectionsCacheState) begin() (version int, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.txs) > 0 {
		s.skipped = true
		return 0, false
	}

	return s.version, true
}

// replace calls set if the cached collections are still the ones of the provided version.
func (s *collectionsCacheState) replace(version int, set func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.version != version {
		return false
	}

	s.version++
	set()

	return true
}

// change calls set and registers the transaction (if any) that is changing the cached collections.
func (s *collectionsCacheState) change(tx *TxAppInfo, set func()) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if tx != nil {
		if s.txs == nil {
			s.txs = map[*TxAppInfo]struct{}{}
		}
		s.txs[tx] = struct{}{}
	}

	s.version++
	set()
}

// endTx unregisters the transaction and reports whether a skipped background reload must be executed.
func (s *collectionsCacheState) endTx(tx *TxAppInfo) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.txs, tx)

	if !s.skipped || len(s.txs) > 0 {
		return false
	}

	s.skipped = false

	return true
}

// reloadCommittedCollections is similar to [BaseApp.ReloadCachedCollections] but it is used by
// the background reloads: it returns errCollectionsTxInProgress if there is a transaction
// that changed the collections (they are reloaded once it ends).
func (app *BaseApp) reloadCommittedCollections() error {
	for {
		version, ok := app.collectionsCache.begin()
		if !ok {
			return errCollectionsTxInProgress
		}

		collections, err := app.FindAllCollections()
		if err != nil {
			return err
		}

		// load them again if they were changed in the meantime
		if app.collectionsCache.replace(version, func() {
			app.Store().Set(StoreKeyCachedCollections, collections)
		}) {
			return nil
		}
	}
}

// dataTxInfo returns the info of the current data db transaction (nil if there is none).
func (app *BaseApp) dataTxInfo() *TxAppInfo {
	if _, ok := app.NonconcurrentDB().(*dbx.Tx); !ok {
		return nil
	}

	info := app.txInfo
	for info != nil && info.isForAuxDB && info.parent != nil {
		info = info.parent.txInfo
	}

	return info
}
