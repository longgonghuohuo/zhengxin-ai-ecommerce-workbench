/** Static, curated examples. Keep provenance visible; these are not current task results. */
export interface ExampleImage {
  src: string
  alt: string
  label: string
  caption: string
}

export interface FeatureExample {
  id: string
  title: string
  description: string
  provenance: string
  before: ExampleImage
  after: ExampleImage
  references: ExampleImage[]
  steps: { title: string; description: string }[]
}
