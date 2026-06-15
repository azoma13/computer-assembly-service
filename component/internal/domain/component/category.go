package component

// Category представляет категорию компонента.
type Category int

const (
	CategoryUnspecified Category = iota
	CategoryMotherboard
	CategoryCPU
	CategoryCPUCooler
	CategoryPSU
	CategorySSD
	CategoryHHD
	CategoryRAM
	CategoryVideoCard
	CategoryCase
	// зарезервировано 10..32
)