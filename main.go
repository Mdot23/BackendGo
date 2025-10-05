package main

import (
	"errors"
	"fmt"
	"log"
)

var (
	ErrNotImplemented = errors.New("Not Implemented")
	ErrTruckNotFound = errors.New("truck not found")
)

type Truck interface {
	LoadCargo() error
	UnloadCargo() error
}

func (e *ElectricTruck) LoadCargo() error {
	e.cargo += 1
	e.battery = -1
	return nil
}

func (e *ElectricTruck) UnloadCargo() error {
	e.cargo = 0
	e.battery += -1
	return nil
}

type NormalTruck struct {
	id string
	cargo int
}

func (t *NormalTruck) LoadCargo() error {
	t.cargo += 1
	return nil
}

func (t *NormalTruck) UnloadCargo() error { 
	t.cargo = 0
	return nil
}

type ElectricTruck struct {
	id string 
	cargo int 
	battery float64
}

// processTruck handles the loading and unloading of a truck.
func processTruck(truck Truck) error {
	fmt.Printf("processing truck %+v \n", truck)
	
	err := truck.LoadCargo()
	if err != nil {
		return fmt.Errorf("error loading cargo: %w", err)
	}

	err = truck.UnloadCargo()
	if err != nil {
		return fmt.Errorf("error unloading cargo: %w", err)
	}

	return nil
}

func main() {
	nt := &NormalTruck{id: "1"}
	et := &ElectricTruck{id: "2"}

	person := make(map[string]interface{}, 0)
	person["name"] = "Jon"
	person["age"] = 41

	age, exists := person["age"].(int)
	if !exists {
		log.Fatal("age deos not exists return")
	}
	log.Println(age)

	err := processTruck(nt)
	if err != nil {
		log.Fatalf("Error processing truck: %s", err)
	}

	err = processTruck(et)
	if err != nil {
		log.Fatalf("Error processing truck: %s", err)
	}
	log.Println(nt.cargo)
	log.Println(et.battery)
  }
