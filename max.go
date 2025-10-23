package piscine

func Max(a []int) int {
  if len(a) == 0{
    return 0
  }
  result:=0
  for _,num:= range a{
    if num > result{
      result = num
    }
  }
  return result
}