package cu

import "fmt"

// LongreadURL returns the web URL of a longread inside a theme of an active course.
func LongreadURL(courseID, themeID, longreadID int) string {
	return fmt.Sprintf("%s/learn/courses/view/actual/%d/themes/%d/longreads/%d",
		BaseURL, courseID, themeID, longreadID)
}
