func simplifyPath(path string) string {
 var st []string
 paths := strings.Split(path, "/")
 for _, curr := range paths {
	if curr == ".." {
		if len(st) > 0 {
			st = st[:len(st)-1]
		}
	} else if curr != "" && curr != "." {
		st = append(st, curr)
	}
 }
 return "/" + strings.Join(st, "/")
}
