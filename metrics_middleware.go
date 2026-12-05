package main

import (
	"fmt"
	"time"

	"github.com/store"
)


type MetricsMiddleware struct {
	inner store.Storer
	getCalls int
	setCalls int 
	deleteCalls int
	lenCalls int

	getMisses int

	totalGetLatency time.Duration
	totalSetLatency time.Duration
}


func NewMetricsMiddeware(inner store.Storer) *MetricsMiddleware {
	return &MetricsMiddleware{inner: inner}
}


func (m *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()
	val, err :=m.inner.Get(key)
	m.totalGetLatency+=time.Since(start)

	if err!= nil{
		m.getMisses++
	}
	m.getCalls++
	return val,err
}

func (m *MetricsMiddleware) Set(key string, val string) (error) {
	start := time.Now()
	err := m.inner.Set(key,val)
	m.totalSetLatency+=time.Since(start)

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

func (m *MetricsMiddleware) Keys() []string {
	return m.inner.Keys()
}

func (m *MetricsMiddleware) Report() {
	fmt.Printf("Total getCalls: (%d) & Total getMisses: (%d)",m.getCalls, m.getMisses)
	fmt.Printf("Total setCalls: (%d)", m.setCalls)
	fmt.Printf("Total deleteCalls: (%d)", m.deleteCalls)
	fmt.Printf("Total lenCalls: (%d)", m.lenCalls)

	if(m.getCalls>0){
		fmt.Printf("Avg. getCall Latency: %v", m.totalGetLatency/time.Duration(m.getCalls))
	}

	if m.setCalls>0 {
		fmt.Printf("Avg. setCall Latency: %v",  m.totalSetLatency/time.Duration(m.setCalls))
	}
}