package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

const channelBuffer = 100

func main() {
	wg := sync.WaitGroup{}
	wg.Add(1)
	t1 := Topic("Test")
	t2 := Topic("Test2")
	broker := NewBroker()
	s1 := NewSubscriber(broker, t1, handleSimpleMsg)
	s2 := NewSubscriber(broker, t1, handleSimpleMsg)
	go s1.Process()
	go s2.Process()
	s3 := NewSubscriber(broker, t2, handleSimpleMsg)
	s4 := NewSubscriber(broker, t2, handleSimpleMsg)
	go s3.Process()
	go s4.Process()
	go func() {
		for i := 0; i <= 10; i++ {
			s := fmt.Sprintf("message %d for the subscriber topic: %s", i, t1)
			broker.Pulish(t1, s)
			s = fmt.Sprintf("message %d for the subscriber topic: %s", i, t2)
			broker.Pulish(t2, s)
		}
		wg.Done()
	}()
	wg.Wait()
	time.Sleep(1*time.Second)
}

func handleSimpleMsg(id int, msg interface{}) {
	v, ok := msg.(string)
	if !ok {
		log.Println("error: not a valid string ")
	} else {
		log.Println("sub id ", id, " got msg: ", v)
	}
}

type Topic string

type Broker struct {
	subIdCounter  int
	mutex         sync.Mutex
	subscriptions sync.Map
}

func NewBroker() *Broker {
	return &Broker{
		subscriptions: sync.Map{},
	}
}
func (b *Broker) Subscribe(t Topic, bus chan interface{}) int {
	v, ok := b.subscriptions.Load(t)
	if ok {
		v = append(v.([]chan interface{}), bus)
		b.subscriptions.Store(t, v)
	} else {
		b.subscriptions.Store(t, []chan interface{}{bus})
	}
	b.subIdCounter++
	return b.subIdCounter
}

func (b *Broker) Pulish(t Topic, msg interface{}) error {
	ch, ok := b.subscriptions.Load(t)
	if !ok {
		return fmt.Errorf("topic not available")
	}
	chanList := ch.([]chan interface{})
	for _, v := range chanList {
		v <- msg
	}
	return nil
}

type Subscriber struct {
	id      int
	broker  *Broker
	topic   Topic
	handler func(int, interface{})
	ch      chan interface{}
}

func (s *Subscriber) Process() {
	for v := range s.ch {
		s.handler(s.id, v)
	}
}

func NewSubscriber(b *Broker, t Topic, handler func(int, interface{})) *Subscriber {
	s := Subscriber{
		broker:  b,
		topic:   t,
		handler: handler,
		ch:      make(chan interface{}, channelBuffer),
	}
	id := b.Subscribe(t, s.ch)
	s.id = id
	return &s
}
