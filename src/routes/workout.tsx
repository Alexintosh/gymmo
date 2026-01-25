import { createFileRoute } from '@tanstack/react-router'
import WorkoutTracker from '../components/WorkoutTracker'

export const Route = createFileRoute('/workout')({
  component: WorkoutTracker,
})