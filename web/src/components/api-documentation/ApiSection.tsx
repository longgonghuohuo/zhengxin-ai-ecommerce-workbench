import React from 'react'
import { ApiEndpoint } from './ApiEndpoint'
import { ApiSection as ApiSectionType, CopyHandler } from './types'

interface ApiSectionProps {
  section: ApiSectionType
  baseUrl: string
  onCopy: CopyHandler
}

export function ApiSection({ section, baseUrl, onCopy }: ApiSectionProps) {
  const { id, title, icon: Icon, description, endpoints } = section

  return (
    <section id={id} className="scroll-mt-8">
      <div className="flex items-center gap-3 mb-6">
        <Icon className="h-6 w-6 text-primary" />
        <h2 className="text-2xl font-bold tracking-tight">{title}</h2>
      </div>
      <div className="prose prose-neutral max-w-none">
        <p className="text-muted-foreground text-lg leading-relaxed mb-6">{description}</p>

        <div className="space-y-8">
          {endpoints.map((endpoint, index) => (
            <div key={endpoint.id}>
              <ApiEndpoint endpoint={endpoint} baseUrl={baseUrl} onCopy={onCopy} />
              {index < endpoints.length - 1 && <div className="mt-8" />}
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
