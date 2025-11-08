import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { detectionApi } from '../services/api'
import Button from '../components/Button'

export default function Dashboard() {
  const { data, isLoading, error } = useQuery({
    queryKey: ['sessions'],
    queryFn: () => detectionApi.getSessions(10, 0),
  })

  if (isLoading) {
    return <div className="text-center py-12">Loading sessions...</div>
  }

  if (error) {
    return (
      <div className="text-center py-12 text-destructive">
        Failed to load sessions
      </div>
    )
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-8">
        <h1 className="text-3xl font-bold">Dashboard</h1>
        <Link to="/detect">
          <Button>Start Detection</Button>
        </Link>
      </div>

      <div className="space-y-4">
        <h2 className="text-xl font-semibold">Recent Sessions</h2>
        {data?.sessions?.length === 0 ? (
          <div className="text-center py-12 text-muted-foreground">
            No sessions yet. Start a detection session to see results here.
          </div>
        ) : (
          <div className="grid gap-4">
            {data?.sessions?.map((session: any) => (
              <div
                key={session.id}
                className="p-4 border rounded-lg hover:bg-accent transition-colors"
              >
                <div className="flex items-center justify-between">
                  <div>
                    <div className="flex items-center gap-2">
                      <span
                        className={`px-2 py-1 rounded text-sm font-medium ${
                          session.result === 'real'
                            ? 'bg-green-100 text-green-800'
                            : 'bg-red-100 text-red-800'
                        }`}
                      >
                        {session.result}
                      </span>
                      <span className="text-sm text-muted-foreground">
                        Confidence: {(session.confidence * 100).toFixed(1)}%
                      </span>
                    </div>
                    <p className="text-sm text-muted-foreground mt-1">
                      {new Date(session.timestamp).toLocaleString()}
                    </p>
                  </div>
                  <Link to={`/sessions/${session.id}`}>
                    <Button variant="outline" size="sm">
                      View Details
                    </Button>
                  </Link>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

