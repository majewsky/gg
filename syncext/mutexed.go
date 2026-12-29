// SPDX-FileCopyrightText: 2026 Stefan Majewsky <majewsky@gmx.net>
// SPDX-License-Identifier: Apache-2.0

// Package syncext contains extensions for package sync from std.
package syncext

import "sync"

// Mutexed holds a value of type T, with all access guarded by a [sync.Mutex].
// It must not be copied after first use.
type Mutexed[T any] struct {
	inner sync.Mutex
	value T
}

// Get returns a shallow copy of the contained value.
func (m *Mutexed[T]) Get() T {
	m.inner.Lock()
	defer m.inner.Unlock()
	return m.value
}

// Set replaces the contained value.
func (m *Mutexed[T]) Set(value T) {
	m.inner.Lock()
	defer m.inner.Unlock()
	m.value = value
}

// Modify calls a function that has exclusive write access to the contained value for the duration of the function call.
//
// Holding on to the pointer after the end of the function call violates the semantics of the mutex.
func (m *Mutexed[T]) Modify(action func(*T)) {
	m.inner.Lock()
	defer m.inner.Unlock()
	action(&m.value)
}

// TryModify is like Modify, but can propagate an error return value from fallible actions.
func (m *Mutexed[T]) TryModify(action func(*T) error) error {
	m.inner.Lock()
	defer m.inner.Unlock()
	return action(&m.value)
}

// RWMutexed holds a value of type T, with all access guarded by a [sync.RWMutex].
// It must not be copied after first use.
type RWMutexed[T any] struct {
	inner sync.RWMutex
	value T
}

// Get returns a shallow copy of the contained value.
func (m *RWMutexed[T]) Get() T {
	m.inner.RLock()
	defer m.inner.RUnlock()
	return m.value
}

// Set replaces the contained value.
func (m *RWMutexed[T]) Set(value T) {
	m.inner.Lock()
	defer m.inner.Unlock()
	m.value = value
}

// Modify calls a function that has exclusive write access to the contained value for the duration of the function call.
//
// Holding on to the pointer after the end of the function call violates the semantics of the mutex.
func (m *RWMutexed[T]) Modify(action func(*T)) {
	m.inner.Lock()
	defer m.inner.Unlock()
	action(&m.value)
}

// TryModify is like Modify, but can propagate an error return value from fallible actions.
func (m *RWMutexed[T]) TryModify(action func(*T) error) error {
	m.inner.Lock()
	defer m.inner.Unlock()
	return action(&m.value)
}
