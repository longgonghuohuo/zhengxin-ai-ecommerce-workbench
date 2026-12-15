import React from 'react'
import { AlertTriangle } from 'lucide-react'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'

interface WarningBarProps {
  title: string
  href?: string
}

export const WarningBar: React.FC<WarningBarProps> = ({ title, href }) => {
  return (
    <Alert className="mb-4 border-amber-500 bg-amber-50">
      <AlertTriangle className="h-4 w-4 text-amber-600" />
      <AlertTitle className="text-amber-800">注意</AlertTitle>
      <AlertDescription className="text-amber-700">
        {href ? (
          <>
            {title.split(href)[0]}
            <a
              href={href}
              target="_blank"
              rel="noopener noreferrer"
              className="text-amber-900 underline hover:text-amber-950"
            >
              {href}
            </a>
            {title.split(href)[1]}
          </>
        ) : (
          title
        )}
      </AlertDescription>
    </Alert>
  )
}
