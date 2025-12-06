package main
import ("fmt"
		"os"
		"strings"

		"github.com/fatih/color"
		"github.com/olekukonko/tablewriter"

)

func main() {
    if len(os.Args) < 2 {
        color.Red("TaskAssistant: <task description>")
        return
    }

   
    task := strings.Join(os.Args[1:], " ")

    
    steps := MainSteps(task)
    steps = deleteDuplicates(steps)

  
    color.Cyan("\nSteps: %s\n", task)

    // Create a table
    table := tablewriter.NewWriter(os.Stdout)
    table.SetHeader([]string{"#", "Step"})

    
    // Append steps to the table with numbering
    for i, step := range steps {
        table.Append([]string{fmt.Sprint(i + 1), step})
    }

    
    table.Render()
}


func MainSteps(task string) []string {
    taskLower := strings.ToLower(task)
	var steps []string

    // Define templates
    templates := map[string][]string{
        "learn": {
            "Find resources",
            "Study fundamentals",
            "Practice with exercises",
            "Build a mini project/demo",
        },
        "build": {
            "Define project goal",
            "Plan structure",
            "Develop the first version",
            "Test and improve upon feedback",
        },
        "write": {
            "Brainstorm ideas",
            "Create outline",
            "Write a first draft",
            "Revise and edit if needed",
            "Publish",
        },
        "study": {
            "Gather materials",
            "Read and take notes",
            "Practice problems/quizzes",
            "Summarize key concepts",
        },
        "clean": {
            "Make a list of areas to clean",
            "Declutter items",
            "Clean surfaces",
            "Organize everything",
            "Do a final check",
        },
        "plan": {
            "Define goal",
            "Research necessities",
            "List tasks",
            "Schedule steps",
            "Review and adjust if needed",
        },
    }

    // Check every keyword
    for keyword, templateSteps := range templates {
        if strings.Contains(taskLower, keyword) {
            steps = append(steps, templateSteps...)
        }
    }

    // Default
    if len(steps) == 0 {
        steps = append(steps,
            "Define the goal",
            "Break it into smaller parts",
            "Work on the first part",
            "Review and adjust",
        )
    }

    return steps
}

func deleteDuplicates(steps []string) []string {
    seen := make(map[string]bool)
    var result []string

    for _, step := range steps {
        if !seen[step] {
            seen[step] = true
            result = append(result, step)
        }
    }

    return result
}

func contains(text, word string) bool {
    return len(text) >= len(word) && 
        (text == word || 
         len(text) > len(word) && 
         (text[:len(word)] == word || 
          text[len(text)-len(word):] == word))
}