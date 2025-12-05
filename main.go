package main

func main() {
	s := NewInvServices()

	s.AddStock("MK789", "Keyboard", 10)
	s.AddStock("MK789", "Keyboard", 80)
	s.AddStock("MK789", "Keyboard", 90)
	s.AddStock("BK654", "Buku", 70)
	s.FindAll()

}
