"use client"

import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { CircleCheckIcon, FileUpIcon, UploadIcon } from "lucide-react"
import { toast } from "sonner"

import { SubmitButton } from "@/components/form/submit-button"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { apiRequest } from "@/lib/api-client"
import { sentenceCase } from "@/lib/form-errors"
import { formatCount } from "@/lib/format"
import type { ImportResult } from "@/lib/types"
import { cn } from "@/lib/utils"

const TEMPLATE = [
  "first_name,last_name,email,gender,job_title,department,job_level,country,hired_on,annual_salary",
  "Mia,Weber,mia.weber@acme.example,female,Product Designer,Design,L2,Germany,2026-01-12,68000",
].join("\n")

const TEMPLATE_URL = `data:text/csv;charset=utf-8,${encodeURIComponent(TEMPLATE)}`

function countEmployees(count: number) {
  return `${formatCount(count)} ${count === 1 ? "employee" : "employees"}`
}

function uploadCsv(file: File, isDryRun: boolean) {
  return apiRequest<ImportResult>(`employees/import?dryRun=${isDryRun}`, {
    method: "POST",
    headers: { "Content-Type": "text/csv" },
    body: file,
  })
}

type FilePickerProps = {
  file: File | null
  isChecking: boolean
  onFile: (file: File) => void
}

function FilePicker({ file, isChecking, onFile }: FilePickerProps) {
  const [isDragging, setIsDragging] = useState(false)

  function choose(files: FileList | null) {
    if (files?.[0]) {
      onFile(files[0])
    }
  }

  return (
    <label
      className={cn(
        "flex cursor-pointer flex-col items-center gap-1 rounded-lg border border-dashed px-6 py-8 text-center text-sm transition-colors focus-within:ring-2 focus-within:ring-ring hover:bg-muted/50",
        isDragging && "border-primary bg-primary/5"
      )}
      onDragOver={(event) => {
        event.preventDefault()
        setIsDragging(true)
      }}
      onDragLeave={() => setIsDragging(false)}
      onDrop={(event) => {
        event.preventDefault()
        setIsDragging(false)
        choose(event.dataTransfer.files)
      }}
    >
      <FileUpIcon className="mb-1 size-5 text-muted-foreground" />
      <span className="max-w-full truncate font-medium">
        {file ? file.name : "Choose a CSV or drop it here"}
      </span>
      <span className="text-muted-foreground">
        {isChecking ? "Checking every row" : "Up to 5,000 rows"}
      </span>
      <input
        type="file"
        accept=".csv,text/csv"
        className="sr-only"
        onChange={(event) => {
          choose(event.target.files)
          event.target.value = ""
        }}
      />
    </label>
  )
}

function ImportProblems({ result }: { result: ImportResult }) {
  return (
    <div className="space-y-2">
      <p className="text-sm">
        {formatCount(result.problems.length)}{" "}
        {result.problems.length === 1 ? "problem" : "problems"} to fix. Nothing
        is saved until every row is valid.
      </p>
      <div className="max-h-56 overflow-y-auto rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Line</TableHead>
              <TableHead>Column</TableHead>
              <TableHead>Problem</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {result.problems.map(({ line, column, message }) => (
              <TableRow key={`${line}-${column}`}>
                <TableCell className="tabular-nums">{line}</TableCell>
                <TableCell className="font-mono text-xs">{column}</TableCell>
                <TableCell className="whitespace-normal">
                  {sentenceCase(message)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}

function ImportForm({ onClose }: { onClose: () => void }) {
  const queryClient = useQueryClient()
  const [file, setFile] = useState<File | null>(null)

  const preview = useMutation({
    mutationFn: (chosen: File) => uploadCsv(chosen, true),
  })
  const save = useMutation({
    mutationFn: (chosen: File) => uploadCsv(chosen, false),
    onSuccess: async (result) => {
      await queryClient.invalidateQueries()
      toast.success(`${countEmployees(result.imported)} added`)
      onClose()
    },
  })

  const result = save.data ?? preview.data
  const error = save.error ?? preview.error
  const isReady =
    !error && result !== undefined && result.problems.length === 0

  function check(chosen: File) {
    setFile(chosen)
    save.reset()
    preview.mutate(chosen)
  }

  return (
    <>
      <div className="min-w-0 space-y-4">
        <FilePicker
          file={file}
          isChecking={preview.isPending}
          onFile={check}
        />
        {error && (
          <p role="alert" className="text-sm text-destructive">
            {sentenceCase(error.message)}
          </p>
        )}
        {!error && result && result.problems.length > 0 && (
          <ImportProblems result={result} />
        )}
        {isReady && (
          <p className="flex items-center gap-2 text-sm">
            <CircleCheckIcon className="size-4 text-primary" />
            {countEmployees(result.validRows)} ready to add
          </p>
        )}
      </div>
      <DialogFooter>
        <Button variant="outline" asChild>
          <a href={TEMPLATE_URL} download="employees-template.csv">
            Download template
          </a>
        </Button>
        <SubmitButton
          type="button"
          disabled={!isReady}
          isPending={save.isPending}
          onClick={() => file && save.mutate(file)}
        >
          Add employees
        </SubmitButton>
      </DialogFooter>
    </>
  )
}

export function ImportDialog() {
  const [isOpen, setIsOpen] = useState(false)

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogTrigger asChild>
        <Button variant="outline">
          <UploadIcon /> Import
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Import employees</DialogTitle>
          <DialogDescription>
            Bring new people in from a spreadsheet. Every row is checked first.
          </DialogDescription>
        </DialogHeader>
        <ImportForm onClose={() => setIsOpen(false)} />
      </DialogContent>
    </Dialog>
  )
}
