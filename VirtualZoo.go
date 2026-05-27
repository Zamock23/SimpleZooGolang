package main

import "fmt"

type Animal interface {
	MakeSound() string
	GetName() string
	GetInfo() string
}

type animal struct {
	name    string
	species string
	age     int
	sound   string
}

func (an animal) MakeSound() string {
	return an.sound
}

func (an animal) GetName() string {
	return an.name
}

func (an animal) GetInfo() string {
	return fmt.Sprintf("Имя: %s, Вид: %s, Возраст: %d", an.name, an.species, an.age)
}

func NewAnimal(name, species string, age int, sound string) Animal {
	var an Animal = animal{name: name, species: species, age: age, sound: sound}
	return an
}

type ZooKeeper struct{}

func (keepr ZooKeeper) Feed(animal Animal) {
	fmt.Printf("Смотритель зоопарка кормит %s. %s!\n", animal.GetName(), animal.MakeSound())
}

func ZooShow(animals []Animal) {
	for _, an := range animals {
		fmt.Println(an.GetInfo())
		fmt.Println(an.MakeSound())
	}
}
