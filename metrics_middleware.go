package main

import "github.com/store"


type MetricsMiddleware struct {
	inner store.Storer
	getCalls int
	setCalls int 
	deleteCalls int
	lenCalls int
}


func NewMetricsMiddeware(inner store.Storer) *MetricsMiddleware {
	return &MetricsMiddleware{inner: inner}
}


func (m *MetricsMiddleware) Get(key string) (string, error) {
	val, err :=m.inner.Get(key)
	m.getCalls++
	return val,err
}

func (m *MetricsMiddleware) Set(key string, val string) (error) {
	err := m.inner.Set(key,val)
	m.setCalls++
	return err
} 

func (m *MetricsMiddleware) Delete(key string) {
	m.inner.Delete(key)
	m.deleteCalls++
}

func (m *MetricsMiddleware) Len() int{
	length := m.inner.Len()
	m.lenCalls++
	return length 
}

func (m *MetricsMiddleware) 