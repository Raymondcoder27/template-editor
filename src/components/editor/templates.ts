export const editorStarterTemplates = {
  basicStarter: {
    name: "Basic Starter",
    html: `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Document</title>
  <style>
      @page {
        size: A4 portrait;
        margin-left: 20mm;
        margin-right: 20mm;
      }
  </style>
</head>
<body>
  <h1>{{.title}}</h1>
  <p>{{.info}}</p>
</body>
</html>`,

    model: `{
  "title": "Hello World",
  "info" : "This is a test"
}`,
    settings: `{
  "pageSize": "A4",
  "orientation": "portrait"
}`,
  },
};
