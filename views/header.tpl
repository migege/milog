<!DOCTYPE html>
<html lang="en">
<head>
  <title>{{.PageTitle}}</title>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="csrf-token" content="{{.XSRFToken}}">
  <script type="text/javascript" src="/static/js/jquery.min.js"></script>
  <link rel="shortcut icon" type="image/x-icon" href="/static/favicon.ico" />
  <link type="text/css" rel="stylesheet" href="/static/css/bootstrap.min.css" />
  <link type="text/css" rel="stylesheet" href="/static/css/default.css" />
  <link type="text/css" rel="stylesheet" href="/static/css/select2.min.css" />
</head>
<body>
<div class="container-fluid">
  <div class="row" id="navtop">
    <div class="col-xs-18 col-md-12">
      <h1><a href="{{.BlogUrl}}" title="{{.BlogTitle}}">{{.BlogTitle}}</a>&nbsp;<small>{{.BlogDesc}}</small></h1>
    </div>
  </div>
  <div class="row" id="container">
