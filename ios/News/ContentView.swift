import SwiftUI
import OpenAPIURLSession
import NewsClient

struct ContentView: View {
    @State private var stories: [NewsClient.Components.Schemas.Story] = []
    @State private var error: Error?
    
    @State private var searchQuery: String = ""
    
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
                await fetchStories(query: searchQuery)
            }
            .refreshable {
                async let sleepHandle: () = Task.sleep(for: .seconds(1))
                await fetchStories(query: searchQuery)
                try? await sleepHandle
            }
            .searchable(text: $searchQuery)
            .onChange(of: searchQuery) { _, newValue in
                Task {
                    await fetchStories(query: newValue)
                }
            }
        }
    }
    
    private func fetchStories(query: String) async {
        let query = query.trimmingCharacters(in: .whitespacesAndNewlines)
        do {
            let client = Client(serverURL: URL(string: "http://localhost:8080")!, transport: URLSessionTransport())
            stories = try await client.getStories(query: .init(q: query.isEmpty ? nil : query)).ok.body.json
        } catch {
            self.error = error
        }
    }
}

extension NewsClient.Components.Schemas.Story: @retroactive Identifiable {}

#Preview {
    ContentView()
}
