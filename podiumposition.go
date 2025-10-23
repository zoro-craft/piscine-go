package piscine

func PodiumPosition(podium [][]string) [][]string {
	slice := make([][]string, len(podium))
	j := 0
	for i := len(podium) - 1; i >= 0; i-- {
		slice[j] = podium[i]
		j++
	}
	return slice
}
