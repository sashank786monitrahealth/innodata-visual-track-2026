# Walkthrough demo script (about 4 minutes)

Before recording: start the server (local with ADC, or the Cloud Run proxy), run one
live comparison to confirm it works, and zoom the browser so strip timestamps read.

| Time | Screen | Say |
|---|---|---|
| 0:00 | Title and UI | "Reading an ambulatory report means connecting a timeline, strips and plots. We test whether multimodal models can do that. It is not a diagnosis benchmark, and every page is synthetic." |
| 0:30 | Family *Window → strip*, seed 42, **Generate pair**; open image 1 | "Four events, one shaded window, four strips in a different order. The model has to read the marker's time and find that timestamp." |
| 1:00 | Image 2 | "Same page, same question, same strips. Only the window moved, so the answer must change. A model passes only if it gets both." |
| 1:30 | **Run mock evaluation** | "These are scripted fixtures, labelled mock. One answers both correctly and passes. One repeats its first answer: half the cases, zero pairs." |
| 2:00 | Family *Trend alignment*, **Generate pair** | "Which event is followed by a rise? A rise just before an event is the distractor. The pair swaps the shapes." |
| 2:25 | Family *Date disambiguation* | "Same clock times on different dates. Neither date nor time alone is enough." |
| 2:45 | Family *All three*, **Run live comparison** | "Two Gemini models on Vertex AI through Google ADK, identical task IDs. They receive only the image and question. The format selector either leaves the reply free or restricts it to A to D." |
| 3:15 | Results table, download JSON and Markdown | Read the actual numbers, with denominators. Show one real failure if there is one. If both models pass everything, say so and show `hard`. |
| 3:40 | Terminal: `go test ./...`; `factory eval -pairs 10` | "Seeded, reproducible, verified in Go before any model call. Same seed, same cases." |

Do not narrate a result you have not seen on screen.
