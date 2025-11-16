import SwiftUI
import OpenAPIURLSession
import NewsClient

struct ContentView: View {
    @State private var stories: [NewsClient.Components.Schemas.Story] = []
    @State private var error: Error?
    
    var body: some View {
        NavigationStack {
            List(stories) { story in
                StoryRowView(story: story)
            }
            .listStyle(.plain)
            .navigationTitle("Stories")
            .overlay {
                if let error {
                    Text(error.localizedDescription)
                        .padding()
                }
            }
            .task {
                let client = Client(serverURL: URL(string: "http://localhost:8080")!, transport: URLSessionTransport())
                
                do {
                    stories = try await client.getStories().ok.body.json
                } catch {
                    self.error = error
                }
            }
        }
    }
}

extension NewsClient.Components.Schemas.Story: @retroactive Identifiable {}

#Preview {
    ContentView()
}
